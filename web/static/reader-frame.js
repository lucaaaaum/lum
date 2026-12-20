// @ts-check
// Runs inside the reader's frame, which is sandboxed without
// allow-same-origin: nothing here can reach the user's session. The book's
// units and resources arrive from the interface through postMessage, already
// fetched with the user's token, so the frame never loads anything from the
// book by URL.
(() => {
	'use strict';

	const XML_NAMESPACE = 'http://www.w3.org/XML/1998/namespace';
	const RESOURCE_ATTRIBUTES = ['src', 'href', 'poster', 'data'];
	const LAZY =
		'[data-lum-src],[data-lum-srcset],[data-lum-poster],[data-lum-data],[data-lum-href]:not(link)';

	/** @type {Map<string, string>} */
	let urls = new Map();
	/** @type {Set<string>} */
	const requested = new Set();
	/** @type {Map<string, Set<Element>>} */
	const waiting = new Map();
	/** @type {IntersectionObserver | null} */
	let observer = null;
	let flow = 'paged';
	let ahead = 10;
	let behind = 5;
	let page = 0;
	let shown = false;

	/** @param {Record<string, unknown>} message */
	function post(message) {
		window.parent.postMessage(message, '*');
	}

	window.addEventListener('message', (event) => {
		if (event.source !== window.parent) {
			return;
		}
		const message = event.data;
		switch (message.type) {
			case 'unit':
				show(message);
				break;
			case 'settings':
				keepingPlace(() => applySettings(message.settings));
				break;
			case 'go':
				go(message.direction);
				break;
			case 'locate':
				goToTarget(message.target);
				break;
			case 'resource':
				arrived(message.id, message.blob);
				break;
		}
	});

	/**
	 * @param {{markup: string, mediaType: string, styles: Record<string, string>,
	 *   files: Record<string, Blob>, settings: Settings, target: Target}} message
	 */
	async function show(message) {
		for (const url of urls.values()) {
			URL.revokeObjectURL(url);
		}
		urls = new Map();
		requested.clear();
		waiting.clear();
		for (const [id, blob] of Object.entries(message.files)) {
			urls.set(id, URL.createObjectURL(blob));
		}
		applySettings(message.settings);

		const parsed = new DOMParser().parseFromString(
			message.markup,
			/** @type {DOMParserSupportedType} */ (message.mediaType)
		);
		const root = parsed.documentElement;
		for (const node of document.head.querySelectorAll('[data-lum-book]')) {
			node.remove();
		}
		const sourceHead = parsed.querySelector('head');
		const sourceBody = parsed.querySelector('body');
		for (const node of sourceHead ? Array.from(sourceHead.children) : []) {
			const style = bookStyle(node, message.styles);
			if (style) {
				document.head.append(style);
			}
		}

		const html = document.documentElement;
		html.lang = root.getAttribute('lang') || root.getAttributeNS(XML_NAMESPACE, 'lang') || '';
		html.dir = root.getAttribute('dir') || '';
		const body = document.body;
		for (const attribute of Array.from(body.attributes)) {
			body.removeAttribute(attribute.name);
		}
		body.replaceChildren();
		if (sourceBody) {
			for (const attribute of Array.from(sourceBody.attributes)) {
				body.setAttributeNS(attribute.namespaceURI, attribute.name, attribute.value);
			}
			for (const child of Array.from(sourceBody.childNodes)) {
				body.append(document.importNode(child, true));
			}
		} else {
			body.append(document.importNode(root, true));
		}
		for (const element of body.querySelectorAll('[style]')) {
			element.setAttribute('style', withUrls(element.getAttribute('style') ?? ''));
		}
		for (const style of body.querySelectorAll('style')) {
			style.textContent = withUrls(style.textContent ?? '');
		}
		observe();

		await document.fonts.ready;
		shown = true;
		goToTarget(message.target);
	}

	/**
	 * @param {Element} node
	 * @param {Record<string, string>} styles
	 */
	function bookStyle(node, styles) {
		const name = node.localName;
		let text;
		if (name === 'link') {
			text = styles[node.getAttribute('data-lum-href') ?? ''];
		} else if (name === 'style') {
			text = node.textContent;
		}
		if (text === undefined || text === null) {
			return null;
		}
		const style = document.createElement('style');
		style.dataset.lumBook = '';
		const media = node.getAttribute('media');
		if (media) {
			style.media = media;
		}
		style.textContent = withUrls(text);
		return style;
	}

	/** @param {string} css */
	function withUrls(css) {
		return css.replace(/url\((["'])lum:([^"']+)\1\)/g, (_, quote, id) => {
			const url = urls.get(id);
			return url ? `url("${url}")` : 'url("about:invalid")';
		});
	}

	/**
	 * @typedef {{flow: 'paged' | 'scrolled', ahead: number, behind: number, css: string}} Settings
	 * @param {Settings} settings
	 */
	function applySettings(settings) {
		flow = settings.flow;
		ahead = settings.ahead;
		behind = settings.behind;
		const style = /** @type {HTMLStyleElement} */ (document.getElementById('lum-reader'));
		style.textContent = settings.css;
		observe();
	}

	/** @param {() => void} change */
	function keepingPlace(change) {
		const at = shown ? position().at : 0;
		change();
		if (shown) {
			requestAnimationFrame(() => goToTarget({ at }));
		}
	}

	// Images come as they get close to the screen: up to `ahead` pages
	// forward and `behind` pages back, a page being a screen. The root must be
	// this document: the implicit root is the top page's viewport, which
	// ignores rootMargin for a frame of another origin, as this sandbox is.
	function observe() {
		observer?.disconnect();
		const margin =
			flow === 'paged'
				? `0px ${ahead * 100}% 0px ${behind * 100}%`
				: `${behind * 100}% 0px ${ahead * 100}% 0px`;
		observer = new IntersectionObserver(nearby, { root: document, rootMargin: margin });
		for (const element of document.body.querySelectorAll(LAZY)) {
			observer.observe(element);
		}
	}

	/** @param {IntersectionObserverEntry[]} entries */
	function nearby(entries) {
		/** @type {string[]} */
		const needed = [];
		for (const entry of entries) {
			if (!entry.isIntersecting) {
				continue;
			}
			observer?.unobserve(entry.target);
			for (const id of resourcesOf(entry.target)) {
				if (urls.has(id)) {
					continue;
				}
				if (!waiting.has(id)) {
					waiting.set(id, new Set());
				}
				waiting.get(id)?.add(entry.target);
				if (!requested.has(id)) {
					requested.add(id);
					needed.push(id);
				}
			}
			load(entry.target);
		}
		if (needed.length > 0) {
			post({ type: 'need', ids: needed });
		}
	}

	/** @param {Element} element */
	function resourcesOf(element) {
		const ids = RESOURCE_ATTRIBUTES.map((name) => element.getAttribute(`data-lum-${name}`));
		const sources = (element.getAttribute('data-lum-srcset') ?? '')
			.split(',')
			.map((candidate) => candidate.trim().split(/\s+/)[0]);
		return [...ids, ...sources].filter((id) => !!id);
	}

	/**
	 * @param {string} id
	 * @param {Blob | undefined} blob
	 */
	function arrived(id, blob) {
		if (blob && !urls.has(id)) {
			urls.set(id, URL.createObjectURL(blob));
		}
		for (const element of waiting.get(id) ?? []) {
			load(element);
		}
		waiting.delete(id);
	}

	/** @param {Element} element */
	function load(element) {
		for (const name of RESOURCE_ATTRIBUTES) {
			const url = urls.get(element.getAttribute(`data-lum-${name}`) ?? '');
			if (url && element.getAttribute(name) !== url) {
				element.setAttribute(name, url);
				decodeAhead(element);
			}
		}
		const sources = element.getAttribute('data-lum-srcset');
		if (sources) {
			const loaded = sources
				.split(',')
				.map((candidate) => candidate.trim().split(/\s+/))
				.filter(([id]) => urls.has(id))
				.map(([id, ...descriptor]) => [urls.get(id), ...descriptor].join(' '));
			if (loaded.length > 0) {
				element.setAttribute('srcset', loaded.join(', '));
				decodeAhead(element);
			}
		}
	}

	// Browsers decode an image when it is first painted, which shows as a
	// blink when the page turns to it; decoding as soon as it arrives avoids it.
	/** @param {Element} element */
	function decodeAhead(element) {
		if (element instanceof HTMLImageElement) {
			element.decode().catch(() => {});
		}
	}

	const scroller = () => document.scrollingElement ?? document.documentElement;

	// In pages, the root is laid out in columns one screen wide, so page n
	// starts n screens to the right.
	function pageCount() {
		return Math.max(1, Math.round(scroller().scrollWidth / window.innerWidth));
	}

	function position() {
		const s = scroller();
		if (flow === 'paged') {
			const pages = pageCount();
			return { at: page / pages, end: (page + 1) / pages, left: pages - page - 1, passed: page };
		}
		const height = Math.max(s.scrollHeight, 1);
		const screen = window.innerHeight;
		return {
			at: s.scrollTop / height,
			end: Math.min(1, (s.scrollTop + screen) / height),
			left: Math.max(0, (s.scrollHeight - s.scrollTop - screen) / screen),
			passed: s.scrollTop / screen
		};
	}

	function report() {
		post({ type: 'position', ...position() });
	}

	/** @param {number} target */
	function turnTo(target) {
		page = Math.min(Math.max(target, 0), pageCount() - 1);
		scroller().scrollLeft = page * window.innerWidth;
		report();
	}

	/**
	 * @typedef {'start' | 'end' | {at: number} | {fragment: string}} Target
	 * @param {Target} target
	 */
	function goToTarget(target) {
		const s = scroller();
		if (flow === 'paged') {
			s.scrollTop = 0;
		} else {
			s.scrollLeft = 0;
			page = 0;
		}
		if (target === 'start') {
			flow === 'paged' ? turnTo(0) : scrollToTop(0);
		} else if (target === 'end') {
			flow === 'paged' ? turnTo(pageCount() - 1) : scrollToTop(s.scrollHeight);
		} else if ('fragment' in target) {
			locate(target.fragment);
		} else if (flow === 'paged') {
			turnTo(Math.floor(target.at * pageCount() + 1e-6));
		} else {
			scrollToTop(target.at * s.scrollHeight);
		}
	}

	/** @param {number} top */
	function scrollToTop(top) {
		scroller().scrollTop = top;
		report();
	}

	/** @param {string} fragment */
	function locate(fragment) {
		const element = fragment ? document.getElementById(fragment) : null;
		if (!element) {
			goToTarget('start');
			return;
		}
		if (flow === 'paged') {
			const left = element.getBoundingClientRect().left + scroller().scrollLeft;
			turnTo(Math.floor(left / window.innerWidth));
		} else {
			element.scrollIntoView({ block: 'start' });
			report();
		}
	}

	/** @param {'next' | 'previous'} direction */
	function go(direction) {
		const s = scroller();
		if (flow === 'paged') {
			const target = page + (direction === 'next' ? 1 : -1);
			if (target < 0 || target >= pageCount()) {
				post({ type: 'edge', direction });
			} else {
				turnTo(target);
			}
			return;
		}
		const atEdge =
			direction === 'next'
				? s.scrollTop + window.innerHeight >= s.scrollHeight - 1
				: s.scrollTop <= 0;
		if (atEdge) {
			post({ type: 'edge', direction });
		} else {
			s.scrollBy({ top: (direction === 'next' ? 1 : -1) * window.innerHeight * 0.9 });
		}
	}

	let pending = false;
	function whenSettled(/** @type {() => void} */ work) {
		if (!pending) {
			pending = true;
			requestAnimationFrame(() => {
				pending = false;
				work();
			});
		}
	}

	// Selecting text can drag the hidden overflow of the columns sideways;
	// the page stays where it was turned to.
	window.addEventListener('scroll', () => {
		if (!shown) {
			return;
		}
		if (flow === 'paged') {
			const left = page * window.innerWidth;
			if (scroller().scrollLeft !== left) {
				scroller().scrollLeft = left;
			}
			return;
		}
		whenSettled(report);
	});

	window.addEventListener('resize', () => {
		if (shown) {
			const { at } = position();
			whenSettled(() => goToTarget({ at }));
		}
	});

	const NEXT_KEYS = ['ArrowRight', 'PageDown', ' '];
	const PREVIOUS_KEYS = ['ArrowLeft', 'PageUp'];

	window.addEventListener('keydown', (event) => {
		const next = NEXT_KEYS.includes(event.key) && !event.shiftKey;
		const previous = PREVIOUS_KEYS.includes(event.key) || (event.key === ' ' && event.shiftKey);
		if (!next && !previous) {
			return;
		}
		const direction = next ? 'next' : 'previous';
		if (flow === 'paged' || event.key.startsWith('Arrow')) {
			event.preventDefault();
			go(direction);
			return;
		}
		const s = scroller();
		const atEdge = next
			? s.scrollTop + window.innerHeight >= s.scrollHeight - 1
			: s.scrollTop <= 0;
		if (atEdge) {
			event.preventDefault();
			post({ type: 'edge', direction });
		}
	});

	document.addEventListener('click', (event) => {
		const target = /** @type {Element | null} */ (event.target);
		const link = target?.closest?.('a');
		if (link) {
			event.preventDefault();
			follow(link);
			return;
		}
		const selection = window.getSelection();
		if (flow !== 'paged' || (selection && !selection.isCollapsed)) {
			return;
		}
		const x = event.clientX / window.innerWidth;
		if (x < 0.3) {
			go('previous');
		} else if (x > 0.7) {
			go('next');
		}
	});

	/** @param {HTMLAnchorElement} link */
	function follow(link) {
		const unit = link.getAttribute('data-lum-unit');
		const fragment = link.getAttribute('data-lum-fragment') ?? '';
		const href = link.getAttribute('href') ?? '';
		if (unit) {
			post({ type: 'navigate', unit, fragment });
		} else if (href.startsWith('#')) {
			post({ type: 'navigate', fragment: decodeURIComponent(href.slice(1)) });
		} else if (/^(https?|mailto|tel):/i.test(href)) {
			post({ type: 'open', href });
		}
	}

	let touch = { x: 0, y: 0 };
	document.addEventListener(
		'touchstart',
		(event) => {
			touch = { x: event.touches[0].clientX, y: event.touches[0].clientY };
		},
		{ passive: true }
	);
	document.addEventListener('touchend', (event) => {
		if (flow !== 'paged') {
			return;
		}
		const dx = event.changedTouches[0].clientX - touch.x;
		const dy = event.changedTouches[0].clientY - touch.y;
		if (Math.abs(dx) > 50 && Math.abs(dx) > Math.abs(dy)) {
			go(dx < 0 ? 'next' : 'previous');
		}
	});

	post({ type: 'ready' });
})();
