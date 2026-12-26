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
	let wheelPaging = 'forward';
	let columns = 1;
	let ahead = 10;
	let behind = 5;
	let page = 0;
	let shown = false;
	/** Where the reader last moved to, which a new layout returns to.
	 * @type {Target | null} */
	let resting = null;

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
			case 'pages':
				showPages(message);
				break;
			case 'page':
				pageArrived(message.id, message.blob);
				break;
			case 'data':
				dataArrived(message.request, message.bytes);
				break;
			case 'typeface':
				addTypeface(message.faces);
				break;
			case 'settings':
				relayout();
				applySettings(message.settings);
				break;
			case 'go':
				go(message.direction);
				break;
			case 'wheel':
				rollFromBench(message);
				break;
			case 'locate':
				goToTarget(message.target);
				break;
			case 'annotations':
				updateAnnotations(message.annotations);
				break;
			case 'adjust':
				adjust(message.id);
				break;
			case 'adjust-step':
				stepEdge(message.edge, message.direction);
				break;
			case 'emphasize':
				emphasized = message.id;
				paint();
				break;
			case 'reveal':
				reveal(message.id, message.target);
				break;
			case 'unselect':
				window.getSelection()?.removeAllRanges();
				break;
			case 'summarize': {
				const source = message.markup
					? new DOMParser().parseFromString(message.markup, message.mediaType)
					: document;
				const summary = summarize(source, message.fragment, message.link);
				post({ type: 'summary', request: message.request, ...summary });
				break;
			}
			case 'resource':
				arrived(message.id, message.blob);
				break;
		}
	});

	/** @type {Promise<unknown>} */
	let typefacesLoaded = Promise.resolve();

	// The frame can fetch nothing, so a typeface lum brings arrives as its
	// files; the text is laid out again once they load, since it changes size.
	/** @param {{family: string, bytes: ArrayBuffer, descriptors: FontFaceDescriptors}[]} faces */
	function addTypeface(faces) {
		const loads = faces.map(async ({ family, bytes, descriptors }) =>
			document.fonts.add(await new FontFace(family, bytes, descriptors).load())
		);
		typefacesLoaded = Promise.allSettled([typefacesLoaded, ...loads]).then(() => {
			countedPages = 0;
			relayout();
		});
	}

	/**
	 * @param {{id: string, markup: string, mediaType: string, styles: Record<string, string>,
	 *   files: Record<string, Blob>, settings: Settings, target: Target, language?: string,
	 *   direction?: string}} message
	 */
	async function show(message) {
		leave();
		for (const url of urls.values()) {
			URL.revokeObjectURL(url);
		}
		urls = new Map();
		requested.clear();
		waiting.clear();
		wordNodes = null;
		shownUnit = message.id;
		shownText = null;
		resting = null;
		ranges.clear();
		stopAdjusting();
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

		// A unit that names no language is in the publication's, which screen
		// readers need to pronounce it.
		const html = document.documentElement;
		html.lang =
			root.getAttribute('lang') ||
			root.getAttributeNS(XML_NAMESPACE, 'lang') ||
			message.language ||
			'';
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
		// The page's direction stays the frame's, which turns pages by columns
		// from the left; the text of a book read from right to left still is.
		if (!html.dir && !body.dir && message.direction === 'rtl') {
			body.dir = 'rtl';
		}
		addRoles(body);
		for (const element of body.querySelectorAll('[style]')) {
			element.setAttribute('style', withUrls(element.getAttribute('style') ?? ''));
		}
		for (const style of body.querySelectorAll('style')) {
			style.textContent = withUrls(style.textContent ?? '');
		}
		freeStyles();
		observe();

		await Promise.all([document.fonts.ready, typefacesLoaded]);
		countedPages = 0;
		shown = true;
		goToTarget(message.target);
		paint();
	}

	// EPUB 3 names the parts of a book with epub:type, which no screen reader
	// reads; DPUB-ARIA's roles say the same to them. A role the book gave
	// stays, and each goes only on the elements ARIA allows it on.
	const DPUB_ROLES = /** @type {Record<string, string>} */ ({
		abstract: 'doc-abstract',
		acknowledgments: 'doc-acknowledgments',
		afterword: 'doc-afterword',
		appendix: 'doc-appendix',
		backlink: 'doc-backlink',
		bibliography: 'doc-bibliography',
		biblioref: 'doc-biblioref',
		chapter: 'doc-chapter',
		colophon: 'doc-colophon',
		conclusion: 'doc-conclusion',
		cover: 'doc-cover',
		credit: 'doc-credit',
		credits: 'doc-credits',
		dedication: 'doc-dedication',
		endnotes: 'doc-endnotes',
		epigraph: 'doc-epigraph',
		epilogue: 'doc-epilogue',
		errata: 'doc-errata',
		example: 'doc-example',
		footnote: 'doc-footnote',
		glossary: 'doc-glossary',
		glossref: 'doc-glossref',
		index: 'doc-index',
		introduction: 'doc-introduction',
		noteref: 'doc-noteref',
		notice: 'doc-notice',
		pagebreak: 'doc-pagebreak',
		'page-list': 'doc-pagelist',
		part: 'doc-part',
		preface: 'doc-preface',
		prologue: 'doc-prologue',
		pullquote: 'doc-pullquote',
		qna: 'doc-qna',
		subtitle: 'doc-subtitle',
		tip: 'doc-tip',
		toc: 'doc-toc'
	});
	const LINK_ROLES = new Set(['doc-backlink', 'doc-biblioref', 'doc-glossref', 'doc-noteref']);
	const SECTIONS = new Set(['section', 'div', 'aside', 'nav', 'article', 'p', 'ol', 'ul', 'span', 'blockquote']);

	/** @param {Element} root */
	function addRoles(root) {
		for (const element of root.querySelectorAll('*')) {
			if (element.hasAttribute('role')) {
				continue;
			}
			const role = epubType(element)
				.split(/\s+/)
				.map((type) => DPUB_ROLES[type.replace(/^.*:/, '')])
				.find((each) => each && allowsRole(element, each));
			if (!role) {
				continue;
			}
			element.setAttribute('role', role);
			if (role === 'doc-pagebreak' && !element.hasAttribute('aria-label')) {
				const label = element.getAttribute('title') || (element.textContent ?? '').trim();
				if (label) {
					element.setAttribute('aria-label', label);
				}
			}
		}
	}

	/** @param {Element} element @param {string} role */
	function allowsRole(element, role) {
		const name = element.localName;
		if (LINK_ROLES.has(role)) {
			return name === 'a' && element.hasAttribute('href');
		}
		switch (role) {
			case 'doc-cover':
				return name === 'img';
			case 'doc-subtitle':
				return /^h[1-6]$/.test(name);
			case 'doc-pagebreak':
				return name === 'span' || name === 'hr' || name === 'div';
			default:
				return SECTIONS.has(name);
		}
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

	/** CSS pixels in each absolute unit of length. */
	const PIXELS = { px: 1, pt: 4 / 3, pc: 16, in: 96, cm: 96 / 2.54, mm: 96 / 25.4, q: 96 / 101.6 };
	/** The ratio of each absolute size to medium, from CSS Fonts Level 4. */
	const NAMED_SIZES = {
		'xx-small': 3 / 5,
		'x-small': 3 / 4,
		small: 8 / 9,
		medium: 1,
		large: 6 / 5,
		'x-large': 3 / 2,
		'xx-large': 2,
		'xxx-large': 3
	};

	// Many books give their text a size in pixels or points, or justify it, and
	// it would never follow what the reader chose.
	function freeStyles() {
		for (const style of document.querySelectorAll('style[data-lum-book], body style')) {
			const { sheet } = /** @type {HTMLStyleElement} */ (style);
			if (sheet) {
				freeRules(sheet.cssRules);
			}
		}
		for (const element of document.body.querySelectorAll('[style]')) {
			if (element instanceof HTMLElement) {
				freeStyle(element.style);
			}
		}
		freeStyle(document.body.style);
	}

	/** @param {CSSRuleList} rules */
	function freeRules(rules) {
		for (const rule of rules) {
			if (rule instanceof CSSStyleRule) {
				freeStyle(rule.style);
			}
			if ('cssRules' in rule) {
				freeRules(/** @type {CSSGroupingRule} */ (rule).cssRules);
			}
		}
	}

	/** @param {CSSStyleDeclaration} style */
	function freeStyle(style) {
		freeFontSize(style);
		freeAlignment(style);
	}

	// Each absolute size becomes the same share of the reader's as it was of the
	// browser's usual 16 pixels.
	/** @param {CSSStyleDeclaration} style */
	function freeFontSize(style) {
		const size = style.fontSize.toLowerCase();
		const [, number, unit] = /^([\d.]+)(px|pt|pc|in|cm|mm|q)$/.exec(size) ?? [];
		const share = unit
			? (Number(number) * PIXELS[/** @type {keyof PIXELS} */ (unit)]) / 16
			: NAMED_SIZES[/** @type {keyof NAMED_SIZES} */ (size)];
		if (share !== undefined) {
			style.setProperty('font-size', `${share}rem`, style.getPropertyPriority('font-size'));
		}
	}

	// Text the book centers or aligns at the end, such as a title or a
	// signature, stays there; the rest follows the reader's alignment.
	/** @param {CSSStyleDeclaration} style */
	function freeAlignment(style) {
		if (['justify', 'left', 'start'].includes(style.textAlign)) {
			style.setProperty(
				'text-align',
				'var(--lum-text-align)',
				style.getPropertyPriority('text-align')
			);
		}
	}

	/**
	 * @typedef {{flow: 'paged' | 'scrolled', wheelPaging: 'forward' | 'backward' | 'off', columns: number, ahead: number, behind: number, css: string, marker?: Marker, tabs?: {material: string, still: boolean}}} Settings
	 * @param {Settings} settings
	 */
	function applySettings(settings) {
		const nextMarker = markerOf(settings.marker);
		if (JSON.stringify(nextMarker) !== JSON.stringify(marker)) {
			marker = nextMarker;
			forgetStyles();
			if (annotations.length > 0) {
				paint();
			}
		}
		handleHost.dataset.material = settings.tabs?.material ?? 'plain';
		handleHost.toggleAttribute('data-still', settings.tabs?.still === true);
		flow = settings.flow;
		wheelPaging = settings.wheelPaging;
		columns = settings.columns;
		ahead = settings.ahead;
		behind = settings.behind;
		const style = /** @type {HTMLStyleElement} */ (document.getElementById('lum-reader'));
		style.textContent = settings.css;
		countedPages = 0;
		observe();
	}

	let relaying = false;

	// Returns to the place the reader was at once the text is laid out again.
	// By the time a resize is known the text has already moved, so the place is
	// the one kept, never the one on screen; and it stays kept until the reader
	// moves, so growing the text and shrinking it back never drifts.
	function relayout() {
		if (!shown || relaying) {
			return;
		}
		relaying = true;
		const place = resting ?? here();
		requestAnimationFrame(() => {
			relaying = false;
			goToTarget(place);
			resting = place;
		});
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

	// In pages, the root is laid out in columns that together fill one screen,
	// so page n starts n screens to the right.
	/** How many pages the unit has, or 0 when its layout may have changed since they were counted. */
	let countedPages = 0;

	function pageCount() {
		countedPages ||= countPages();
		return countedPages;
	}

	// A unit's text ends before its last page does, by the page's margin and any
	// column to spare, and a browser scrolls no further than the content: an empty element, out
	// of the body so no CFI counts it, takes the content to the page's end.
	// Hiding it to measure may move the scroll, which is put back.
	const pageEnd = document.createElement('div');
	pageEnd.setAttribute('aria-hidden', 'true');
	pageEnd.style.cssText = 'position: absolute; top: 0; width: 1px; height: 1px; pointer-events: none';

	function countPages() {
		const s = scroller();
		const left = s.scrollLeft;
		pageEnd.remove();
		const filled = Math.round(s.scrollWidth / (window.innerWidth / columns));
		const count = Math.max(1, Math.ceil(filled / columns));
		pageEnd.style.left = `${count * window.innerWidth - 1}px`;
		document.documentElement.append(pageEnd);
		s.scrollLeft = left;
		return count;
	}

	document.addEventListener('load', () => (countedPages = 0), true);

	function position() {
		if (fixed) {
			return pagePosition();
		}
		const s = scroller();
		if (flow === 'paged') {
			const count = pageCount();
			return {
				at: page / count,
				end: (page + 1) / count,
				left: count - page - 1,
				passed: page,
				page: page + 1,
				pages: count
			};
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

	/** @returns {Target} */
	function here() {
		if (fixed) {
			const { unit, at } = pagePosition();
			return { unit, at };
		}
		return { at: position().at, ...anchor() };
	}

	function report() {
		if (!relaying) {
			resting = here();
		}
		post({ type: 'position', ...position(), ...anchor() });
		reportMarks();
		placeHandles();
		if (selected) {
			selectionSettles();
		}
	}

	// The place on screen is also kept as an EPUB CFI from the document's root
	// and the text that starts there, which find it again on a screen that
	// breaks pages elsewhere, where the share of the unit cannot.
	const QUOTE_LENGTH = 100;

	/** @returns {{cfi?: string, text?: string}} */
	function anchor() {
		if (fixed) {
			return {};
		}
		const point = firstVisible();
		return point ? { cfi: cfiOf(point), text: quoteFrom(point) } : {};
	}

	/** @typedef {{node: Text, offset: number}} Point */

	/** @type {Text[] | null} */
	let wordNodes = null;

	function wordsInOrder() {
		if (!wordNodes) {
			wordNodes = [];
			const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
			for (let node = walker.nextNode(); node; node = walker.nextNode()) {
				if (/\S/.test(/** @type {Text} */ (node).data)) {
					wordNodes.push(/** @type {Text} */ (node));
				}
			}
		}
		return wordNodes;
	}

	/** @returns {Point | null} */
	function firstVisible() {
		const nodes = wordsInOrder();
		const node = nodes[firstIndex(nodes.length, (i) => !beforeScreen(lastRectOf(nodes[i])))];
		if (!node) {
			return null;
		}
		const offset = firstIndex(node.data.length, (i) => !beforeScreen(charRect(node, i)));
		const rect = charRect(node, Math.min(offset, node.data.length - 1));
		return rect && onScreen(rect) ? { node, offset } : null;
	}

	/**
	 * The first index below length for which test holds, or length, when it
	 * holds for every index after the first that does, as for nodes and
	 * characters in reading order.
	 * @param {number} length
	 * @param {(index: number) => boolean} test
	 */
	function firstIndex(length, test) {
		let low = 0;
		let high = length;
		while (low < high) {
			const middle = (low + high) >> 1;
			if (test(middle)) {
				high = middle;
			} else {
				low = middle + 1;
			}
		}
		return low;
	}

	/** @param {Text} node */
	function lastRectOf(node) {
		const range = document.createRange();
		range.selectNodeContents(node);
		const rects = range.getClientRects();
		return rects[rects.length - 1] ?? null;
	}

	/**
	 * @param {Text} node
	 * @param {number} offset
	 */
	function charRect(node, offset) {
		const range = document.createRange();
		range.setStart(node, offset);
		range.setEnd(node, Math.min(offset + 1, node.data.length));
		return range.getClientRects()[0] ?? null;
	}

	/** @param {DOMRect | null} rect */
	function beforeScreen(rect) {
		if (!rect) {
			return true;
		}
		return flow === 'paged' ? rect.right <= 0 : rect.bottom <= 0;
	}

	/** @param {DOMRect} rect */
	function onScreen(rect) {
		return flow === 'paged' ? rect.left < window.innerWidth : rect.top < window.innerHeight;
	}

	// EPUB CFI numbers an element's children: elements are even, from 2, and
	// the runs of text around them odd, so a run keeps its number whatever
	// text nodes the parser split it into.
	/** @param {Point} point */
	function cfiOf({ node, offset }) {
		let elementsBefore = 0;
		let characters = offset;
		let sameRun = true;
		for (let sibling = node.previousSibling; sibling; sibling = sibling.previousSibling) {
			if (sibling.nodeType === Node.ELEMENT_NODE) {
				elementsBefore++;
				sameRun = false;
			} else if (sameRun && sibling.nodeType === Node.TEXT_NODE) {
				characters += /** @type {Text} */ (sibling).data.length;
			}
		}
		let path = `/${elementsBefore * 2 + 1}:${characters}`;
		for (
			let element = node.parentElement;
			element && element !== document.documentElement;
			element = element.parentElement
		) {
			const index = Array.prototype.indexOf.call(element.parentElement?.children ?? [], element);
			const assertion = element.id ? `[${element.id.replace(/[\^[\](),;=]/g, '^$&')}]` : '';
			path = `/${index * 2 + 2}${assertion}${path}`;
		}
		return path;
	}

	/** @param {Point} point */
	function quoteFrom({ node, offset }) {
		const nodes = wordsInOrder();
		let text = node.data.slice(offset);
		for (let i = nodes.indexOf(node) + 1; i < nodes.length && text.length < QUOTE_LENGTH * 2; i++) {
			text += nodes[i].data;
		}
		return collapse(text).trimStart().slice(0, QUOTE_LENGTH) || undefined;
	}

	/** @param {string} text */
	function collapse(text) {
		return text.replace(/\s+/g, ' ');
	}

	const CFI_STEP = /\/(\d+)(?:\[((?:\^.|[^\]^])*)\])?/y;

	/**
	 * The point a CFI from the document's root names. An element's id, when
	 * the CFI asserts one, wins over its number, which a changed book shifts.
	 * @param {string} cfi
	 * @returns {Point | null}
	 */
	function pointOfCfi(cfi) {
		/** @type {{index: number, id?: string}[]} */
		const steps = [];
		CFI_STEP.lastIndex = 0;
		let end = 0;
		for (let match = CFI_STEP.exec(cfi); match; match = CFI_STEP.exec(cfi)) {
			steps.push({ index: Number(match[1]), id: match[2]?.replace(/\^(.)/g, '$1') });
			end = CFI_STEP.lastIndex;
		}
		const characters = /^:(\d+)$/.exec(cfi.slice(end));
		const run = steps.pop();
		if (!characters || !run || run.index % 2 === 0) {
			return null;
		}
		/** @type {Element} */
		let element = document.documentElement;
		for (const step of steps) {
			const byId = step.id ? document.getElementById(step.id) : null;
			const child = step.index % 2 === 0 ? element.children[step.index / 2 - 1] : undefined;
			if (!byId && !child) {
				return null;
			}
			element = byId ?? /** @type {Element} */ (child);
		}
		return pointInRun(element, (run.index - 1) / 2, Number(characters[1]));
	}

	/**
	 * @param {Element} element
	 * @param {number} elementsBefore
	 * @param {number} characters
	 * @returns {Point | null}
	 */
	function pointInRun(element, elementsBefore, characters) {
		let seen = 0;
		let left = characters;
		for (const child of Array.from(element.childNodes)) {
			if (child.nodeType === Node.ELEMENT_NODE) {
				seen++;
				if (seen > elementsBefore) {
					break;
				}
			} else if (seen === elementsBefore && child.nodeType === Node.TEXT_NODE) {
				const text = /** @type {Text} */ (child);
				if (left < text.data.length) {
					return { node: text, offset: left };
				}
				left -= text.data.length;
			}
		}
		return null;
	}

	/**
	 * Where a passage saved by quoteFrom starts, comparing text with its runs
	 * of white space collapsed, as it was saved.
	 * @param {string} quote
	 * @returns {Point | null}
	 */
	function pointOfText(quote) {
		let text = '';
		/** @type {Point[]} */
		const points = [];
		let space = true;
		for (const node of wordsInOrder()) {
			for (let i = 0; i < node.data.length; i++) {
				const blank = /\s/.test(node.data[i]);
				if (blank && space) {
					continue;
				}
				text += blank ? ' ' : node.data[i];
				points.push({ node, offset: i });
				space = blank;
			}
		}
		const at = text.indexOf(quote);
		return at < 0 ? null : points[at];
	}

	/** @param {Point} point */
	function goToPoint({ node, offset }) {
		const rect = charRect(node, Math.min(offset, Math.max(node.data.length - 1, 0)));
		const box = rect ?? node.parentElement?.getBoundingClientRect();
		if (!box) {
			return false;
		}
		if (flow === 'paged') {
			turnTo(Math.floor((box.left + scroller().scrollLeft) / window.innerWidth));
		} else {
			scrollToTop(box.top + scroller().scrollTop);
		}
		return true;
	}

	/** @param {number} target */
	function turnTo(target) {
		page = Math.min(Math.max(target, 0), pageCount() - 1);
		scroller().scrollLeft = page * window.innerWidth;
		report();
	}

	/**
	 * @typedef {'start' | 'end' | {at: number, cfi?: string, text?: string} | {fragment: string} | {unit: string, at?: number}} Target
	 * @param {Target} target
	 */
	function goToTarget(target) {
		if (fixed) {
			goToPage(target);
			return;
		}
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
		} else if (goToAnchor(target)) {
			return;
		} else if (flow === 'paged') {
			turnTo(Math.floor(target.at * pageCount() + 1e-6));
		} else {
			scrollToTop(target.at * s.scrollHeight);
		}
	}

	/** @param {{cfi?: string, text?: string}} target */
	function goToAnchor({ cfi, text }) {
		const point = (cfi ? pointOfCfi(endsOfCfi(cfi)[0]) : null) ?? (text ? pointOfText(text) : null);
		return point !== null && goToPoint(point);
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
			const step = (fixed ? columns : 1) * (direction === 'next' ? 1 : -1);
			const target = (fixed ? current : page) + step;
			if (target < 0 || target >= (fixed ? pages.length : pageCount())) {
				post({ type: 'edge', direction });
			} else if (fixed) {
				turnToPage(target);
			} else {
				turnTo(target);
			}
			return;
		}
		if (atScrollEdge(direction)) {
			post({ type: 'edge', direction });
		} else {
			s.scrollBy({ top: (direction === 'next' ? 1 : -1) * window.innerHeight * 0.9 });
		}
	}

	/** @param {'next' | 'previous'} direction */
	function atScrollEdge(direction) {
		const s = scroller();
		return direction === 'next'
			? s.scrollTop + window.innerHeight >= s.scrollHeight - 1
			: s.scrollTop <= 0;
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
		if (fixed) {
			if (flow === 'scrolled') {
				noteEdge();
				whenSettled(() => {
					refreshPages();
					report();
				});
			}
			return;
		}
		if (flow === 'paged') {
			const left = page * window.innerWidth;
			if (scroller().scrollLeft !== left) {
				scroller().scrollLeft = left;
			}
			return;
		}
		noteEdge();
		whenSettled(report);
	});

	window.addEventListener('resize', () => {
		countedPages = 0;
		relayout();
	});

	const NEXT_KEYS = ['ArrowRight', 'PageDown', ' '];
	const PREVIOUS_KEYS = ['ArrowLeft', 'PageUp'];

	// The frame has its own focus, so a key pressed in the book never reaches
	// the page: every key it does not use is handed on, for the page's
	// shortcuts and Escape to work wherever focus is.
	const KEPT_KEYS = ['Tab', 'Shift', 'Control', 'Alt', 'Meta', 'CapsLock'];

	window.addEventListener('keydown', (event) => {
		const next = NEXT_KEYS.includes(event.key) && !event.shiftKey;
		const previous = PREVIOUS_KEYS.includes(event.key) || (event.key === ' ' && event.shiftKey);
		if (!next && !previous) {
			if (!KEPT_KEYS.includes(event.key) && !event.target?.closest?.('input, textarea, select')) {
				post({
					type: 'key',
					key: event.key,
					ctrlKey: event.ctrlKey,
					altKey: event.altKey,
					metaKey: event.metaKey,
					shiftKey: event.shiftKey
				});
			}
			return;
		}
		const direction = next ? 'next' : 'previous';
		if (flow === 'paged' || event.key.startsWith('Arrow')) {
			event.preventDefault();
			go(direction);
			return;
		}
		if (atScrollEdge(direction)) {
			event.preventDefault();
			post({ type: 'edge', direction });
		}
	});

	// Moving through the book from the keyboard, as a screen reader's cursor
	// or the browser's caret do, takes the page along, so what has focus or
	// ends the selection is on screen, and the place saved is where the
	// reader is.
	document.addEventListener('focusin', (event) => {
		const target = event.target;
		if (target instanceof Element && target !== document.body) {
			keepInView(target, target.getBoundingClientRect());
		}
	});

	document.addEventListener('selectionchange', () => {
		const selection = window.getSelection();
		const node = selection?.focusNode;
		if (dragging || !node || !selection.rangeCount || (touching && selection.isCollapsed)) {
			return;
		}
		const range = document.createRange();
		range.setStart(node, selection.focusOffset);
		const rect = range.getClientRects()[0] ?? node.parentElement?.getBoundingClientRect();
		if (rect) {
			keepInView(node, rect);
		}
	});

	/**
	 * @param {Node} node
	 * @param {DOMRect} rect
	 */
	function keepInView(node, rect) {
		if (!shown || handleHost.contains(node)) {
			return;
		}
		if (fixed) {
			const index = pages.findIndex((page) => page.element.contains(node));
			if (flow === 'paged' && index >= 0 && (index < current || index > lastTurned())) {
				turnToPage(index);
			}
			return;
		}
		if (flow === 'paged') {
			// The browser may already have scrolled to it, so its page is found
			// from where it lies in the unit, not on screen.
			const holding = Math.floor((rect.left + scroller().scrollLeft) / window.innerWidth);
			if (holding !== page) {
				turnTo(holding);
			}
		} else if (rect.bottom < 0 || rect.top >= window.innerHeight) {
			scrollToTop(rect.top + scroller().scrollTop - window.innerHeight / 3);
		}
	}

	// After calibre's paged mode: a wheel with clicks reports lines or pages,
	// and each click turns a page at once; a touchpad, or a wheel the browser
	// smooths, reports pixels, which add up until they pass WHEEL_THRESHOLD
	// and turn one page. The sum starts over after a pause or a change of
	// direction, so what is left of one gesture never turns a page in the
	// next. Wheel deltas are CSS pixels, so no screen needs another threshold.
	const WHEEL_THRESHOLD = 60;
	const WHEEL_IDLE = 1000;
	let wheelSum = { forward: true, pixels: 0, at: -Infinity };

	window.addEventListener(
		'wheel',
		(event) => {
			if (event.ctrlKey) {
				return;
			}
			const movement = movementOf(event);
			if (flow === 'scrolled') {
				crossEdge(movement);
				return;
			}
			event.preventDefault();
			turnByWheel(movement);
		},
		{ passive: false }
	);

	/**
	 * @typedef {{inPixels: boolean, deltaX: number, deltaY: number}} WheelMovement
	 * Firefox answers in pixels once the deltas are read, so the unit is read first.
	 * @param {WheelEvent} event
	 * @returns {WheelMovement}
	 */
	function movementOf(event) {
		const inPixels = event.deltaMode === WheelEvent.DOM_DELTA_PIXEL;
		return { inPixels, deltaX: event.deltaX, deltaY: event.deltaY };
	}

	/**
	 * The wheel rolled on the bench around the book, which reads as on the page.
	 * @param {WheelMovement} movement
	 */
	function rollFromBench(movement) {
		if (!shown) {
			return;
		}
		if (flow === 'paged') {
			turnByWheel(movement);
			return;
		}
		crossEdge(movement);
		scroller().scrollBy({ top: movement.deltaY * (movement.inPixels ? 1 : LINE_SCROLLED) });
	}

	const LINE_SCROLLED = 40;

	/** @param {WheelMovement} movement */
	function turnByWheel(movement) {
		const delta = wheelPaging === 'off' ? 0 : wheelDelta(movement);
		if (!delta) {
			return;
		}
		const forward = delta > 0;
		if (!movement.inPixels) {
			wheelSum = { forward, pixels: 0, at: -Infinity };
			go(forward ? 'next' : 'previous');
			return;
		}
		const now = performance.now();
		if (now - wheelSum.at > WHEEL_IDLE || wheelSum.forward !== forward) {
			wheelSum = { forward, pixels: 0, at: now };
		}
		wheelSum.pixels += Math.abs(delta);
		wheelSum.at = now;
		if (wheelSum.pixels > WHEEL_THRESHOLD) {
			wheelSum.pixels = 0;
			go(forward ? 'next' : 'previous');
		}
	}

	/**
	 * A wheel's movement along its main axis, positive forward.
	 * Sideways, as a touchpad swipes, right is always forward; down is,
	 * unless the reader turned the wheel around.
	 * @param {WheelMovement} movement
	 */
	function wheelDelta({ deltaX, deltaY }) {
		if (Math.abs(deltaX) > Math.abs(deltaY)) {
			return deltaX;
		}
		return wheelPaging === 'backward' ? -deltaY : deltaY;
	}

	// After calibre's flow mode: rolling past the end of a unit opens the
	// next one, and past its start the previous one, once the reader has
	// rested at that edge for EDGE_DELAY, so the rest of a strong roll never
	// skips the end of a unit the reader has not seen.
	const EDGE_DELAY = 500;
	/** @type {{direction: 'next' | 'previous', since: number} | null} */
	let restingAt = null;

	function noteEdge() {
		const direction = atScrollEdge('next')
			? 'next'
			: atScrollEdge('previous')
				? 'previous'
				: null;
		if (direction !== restingAt?.direction) {
			restingAt = direction && { direction, since: performance.now() };
		}
	}

	/** @param {WheelMovement} movement */
	function crossEdge({ deltaX, deltaY }) {
		if (Math.abs(deltaY) <= Math.abs(deltaX)) {
			return;
		}
		const now = performance.now();
		const direction = deltaY > 0 ? 'next' : 'previous';
		if (!atScrollEdge(direction)) {
			return;
		}
		if (restingAt?.direction !== direction) {
			restingAt = { direction, since: now };
		} else if (now - restingAt.since >= EDGE_DELAY) {
			restingAt = null;
			post({ type: 'edge', direction });
		}
	}

	document.addEventListener('click', (event) => {
		const target = /** @type {Element | null} */ (event.target);
		if (target === handleHost) {
			return;
		}
		const link = target?.closest?.('a');
		if (link) {
			event.preventDefault();
			leave();
			follow(link);
			return;
		}
		if (selecting()) {
			return;
		}
		const found = annotationsAt(event.clientX, event.clientY);
		if (found.length > 0) {
			const range = ranges.get(found[0].id);
			post({
				type: 'annotation',
				ids: found.map(({ id }) => id),
				rect: range ? linesOnScreen(range) : null
			});
			return;
		}
		const x = event.clientX / window.innerWidth;
		if (flow !== 'paged' || (x >= 0.3 && x <= 0.7)) {
			post({ type: 'middle', touch: event.pointerType === 'touch' });
		} else if (x < 0.3) {
			go('previous');
		} else {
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
		} else if (EXTERNAL.test(href)) {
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
		if (flow !== 'paged' || selecting() || event.target === handleHost) {
			return;
		}
		const dx = event.changedTouches[0].clientX - touch.x;
		const dy = event.changedTouches[0].clientY - touch.y;
		if (Math.abs(dx) > 50 && Math.abs(dx) > Math.abs(dy)) {
			go(dx < 0 ? 'next' : 'previous');
		}
	});

	// Pointing at a link previews where it leads, in a popup the interface
	// draws over the frame. The frame tells it which link is pointed at and,
	// when asked, summarizes where a link leads; it never hands it markup,
	// only a small tree of text, emphasis and links, which the interface
	// renders as text, so nothing in a book reaches its page.
	const EPUB_NAMESPACE = 'http://www.idpf.org/2007/ops';
	const NOTE_TYPE = /\b(footnote|endnote|rearnote|note)\b/;
	const NOTE_ROLE = /\bdoc-(footnote|endnote)\b/;
	const NOTE_MARKER = /^[[(]?(\d{1,4}|[*†‡§¶#]{1,3}|[ivxlcdm]{1,6}|[a-z])[\])]?$/i;
	const NOTE_LENGTH = 600;
	const PASSAGE_LENGTH = 300;
	const PREVIEW_DELAY = 350;
	const EXTERNAL = /^(https?|mailto|tel):/i;
	const HEADINGS = 'h1, h2, h3, h4, h5, h6';
	const BLOCKS = new Set([
		'p', 'div', 'li', 'dd', 'dt', 'blockquote', 'aside', 'section',
		'h1', 'h2', 'h3', 'h4', 'h5', 'h6', 'tr', 'figcaption'
	]);
	const EMPHASIS = /** @type {Record<string, string>} */ ({
		em: 'em', i: 'em', cite: 'em', dfn: 'em', var: 'em',
		strong: 'strong', b: 'strong', sup: 'sup', sub: 'sub'
	});

	/** @type {HTMLAnchorElement | null} */
	let hovered = null;
	/** @type {ReturnType<typeof setTimeout> | undefined} */
	let previewTimer;
	let previewId = 0;

	document.addEventListener('pointerover', (event) => {
		if (event.pointerType !== 'mouse' && event.pointerType !== 'pen') {
			return;
		}
		const target = /** @type {Element | null} */ (event.target);
		const link = /** @type {HTMLAnchorElement | null} */ (target?.closest?.('a[href]') ?? null);
		if (link === hovered) {
			return;
		}
		leave();
		if (link) {
			hovered = link;
			previewTimer = setTimeout(() => preview(link), PREVIEW_DELAY);
		}
	});

	// A link reached from the keyboard previews where it leads as one pointed
	// at does, and leaving it closes the preview.
	document.addEventListener('focusin', (event) => {
		const link = event.target instanceof Element ? event.target.closest('a[href]') : null;
		if (link === hovered) {
			return;
		}
		leave();
		if (link instanceof HTMLAnchorElement) {
			hovered = link;
			previewTimer = setTimeout(() => preview(link), PREVIEW_DELAY);
		}
	});

	document.addEventListener('focusout', (event) => {
		const next = /** @type {Node | null} */ (event.relatedTarget);
		if (hovered && !(next && hovered.contains(next))) {
			leave();
		}
	});

	// The note whose passage is pointed at stands out in the margin as the
	// passage does when its note is pointed at.
	/** @type {string | null} */
	let pointedNote = null;
	let pointing = 0;
	document.addEventListener('pointermove', (event) => {
		const { clientX, clientY } = event;
		const peeks = event.pointerType !== 'touch' && event.buttons === 0;
		cancelAnimationFrame(pointing);
		pointing = requestAnimationFrame(() => {
			const found = annotationsAt(clientX, clientY).find(({ marked, bookmark }) => marked && !bookmark);
			const id = found?.id ?? null;
			if (id !== pointedNote) {
				pointedNote = id;
				const range = id !== null && peeks && !hovered ? ranges.get(id) : null;
				post({ type: 'note-pointed', id, rect: range ? linesOnScreen(range) : null });
			}
		});
	});

	document.documentElement.addEventListener('pointerleave', () => {
		cancelAnimationFrame(pointing);
		if (pointedNote !== null) {
			pointedNote = null;
			post({ type: 'note-pointed', id: null });
		}
	});

	document.addEventListener('pointerout', (event) => {
		const next = /** @type {Node | null} */ (event.relatedTarget);
		if (hovered && !(next && hovered.contains(next))) {
			leave();
		}
	});

	function leave() {
		clearTimeout(previewTimer);
		if (hovered) {
			hovered = null;
			post({ type: 'unpoint', id: previewId });
		}
	}

	/** @param {HTMLAnchorElement} link */
	function preview(link) {
		const to = destination(link);
		if (to) {
			const { left, top, right, bottom } = link.getBoundingClientRect();
			post({ type: 'point', id: ++previewId, rect: { left, top, right, bottom }, ...to });
		}
	}

	/**
	 * Where a link leads: a unit of the book (none for the one it is in) and
	 * an element of it, or a site.
	 * @param {Element} link
	 */
	function destination(link) {
		const href = link.getAttribute('href') ?? '';
		const unit = link.getAttribute('data-lum-unit');
		if (unit) {
			return { unit, fragment: link.getAttribute('data-lum-fragment') ?? '', link: describe(link) };
		}
		if (href.startsWith('#')) {
			return { unit: null, fragment: decodeURIComponent(href.slice(1)), link: describe(link) };
		}
		return EXTERNAL.test(href) ? { href } : null;
	}

	/**
	 * What the link itself says about being a note reference.
	 * @typedef {{ids: string[], noteref: boolean, marker: boolean, raised: boolean}} LinkInfo
	 * @param {Element} link
	 * @returns {LinkInfo}
	 */
	function describe(link) {
		const raisedBy = link.closest('sup');
		return {
			ids: [link.id, raisedBy?.id ?? ''].filter(Boolean),
			noteref:
				/\bnoteref\b/.test(epubType(link)) ||
				/\bdoc-noteref\b/.test(link.getAttribute('role') ?? ''),
			marker: NOTE_MARKER.test((link.textContent ?? '').trim()),
			raised:
				!!raisedBy ||
				!!link.querySelector('sup') ||
				(link.ownerDocument === document && getComputedStyle(link).verticalAlign === 'super')
		};
	}

	/** @param {Element} element */
	function epubType(element) {
		return element.getAttributeNS(EPUB_NAMESPACE, 'type') || element.getAttribute('epub:type') || '';
	}

	/**
	 * Takes what a preview shows from the document the link leads into: a
	 * whole note, or the heading and the start of a passage.
	 * @param {Document} source
	 * @param {string} fragment
	 * @param {LinkInfo} link
	 */
	function summarize(source, fragment, link) {
		const body = source.body ?? source.documentElement;
		const target = (fragment && source.getElementById(fragment)) || body;
		const note = target === body ? null : noteOf(target, link);
		if (note) {
			const backlink = (/** @type {Element} */ element) => pointsTo(element, link.ids);
			return { kind: 'note', body: paragraphs(note, backlink, NOTE_LENGTH) };
		}
		return { kind: 'link', ...passage(target) };
	}

	/**
	 * The note a link leads to, when the book marks it as one (EPUB 3 or
	 * DPUB-ARIA) or, failing that, when the link looks like a note reference:
	 * a short marker raised above the line, or one the note links back to.
	 * @param {Element} target
	 * @param {LinkInfo} link
	 */
	function noteOf(target, link) {
		const marked = markedNote(target);
		if (marked) {
			return marked;
		}
		const block = target.closest('p, li, aside, dd, div') ?? target;
		const whole = BLOCKS.has(target.localName) ? target : block;
		if (link.noteref) {
			return whole;
		}
		if (!link.marker) {
			return null;
		}
		if (link.raised || [...block.querySelectorAll('a')].some((a) => pointsTo(a, link.ids))) {
			return whole;
		}
		return null;
	}

	/** @param {Element} target */
	function markedNote(target) {
		for (let element = /** @type {Element | null} */ (target); element; element = element.parentElement) {
			if (element.localName === 'body') {
				return null;
			}
			if (NOTE_TYPE.test(epubType(element)) || NOTE_ROLE.test(element.getAttribute('role') ?? '')) {
				return element;
			}
		}
		return null;
	}

	/**
	 * @param {Element} element
	 * @param {string[]} ids
	 */
	function pointsTo(element, ids) {
		if (element.localName !== 'a' || ids.length === 0) {
			return false;
		}
		const href = element.getAttribute('href') ?? '';
		const fragment = element.getAttribute('data-lum-fragment') ?? decodeURIComponent(href.slice(1));
		return href.startsWith('#') && ids.includes(fragment);
	}

	/** @param {Element} target */
	function passage(target) {
		const heading = target.matches(HEADINGS) ? target : target.querySelector(HEADINGS);
		const paragraph = firstParagraph(target);
		const noteref = (/** @type {Element} */ element) =>
			element.localName === 'sup' && !!element.querySelector('a');
		return {
			title: heading ? paragraphs(heading, noteref, 120)[0] ?? [] : [],
			body: paragraph ? paragraphs(paragraph, noteref, PASSAGE_LENGTH) : []
		};
	}

	/** @param {Element} target */
	function firstParagraph(target) {
		if (target.localName === 'p' && textOf(target)) {
			return target;
		}
		const root = target.ownerDocument.body ?? target.ownerDocument.documentElement;
		const walker = target.ownerDocument.createTreeWalker(root, NodeFilter.SHOW_ELEMENT);
		walker.currentNode = target;
		for (let node = walker.nextNode(); node; node = walker.nextNode()) {
			const element = /** @type {Element} */ (node);
			if (element.localName === 'p' && textOf(element)) {
				return element;
			}
		}
		return null;
	}

	/** @param {Element} element */
	function textOf(element) {
		return (element.textContent ?? '').trim();
	}

	/**
	 * The text of an element as paragraphs of text and emphasis, cut with an
	 * ellipsis past length characters.
	 * @typedef {string | {tag: string, children: RichNode[], link?: object}} RichNode
	 * @param {Element} root
	 * @param {(element: Element) => boolean} skip
	 * @param {number} length
	 * @returns {RichNode[][]}
	 */
	function paragraphs(root, skip, length) {
		/** @type {RichNode[][]} */
		const result = [[]];
		let left = length;
		let cut = false;

		/**
		 * @param {Node} node
		 * @param {RichNode[]} into
		 */
		function add(node, into) {
			if (left <= 0) {
				cut = true;
				return;
			}
			if (node.nodeType === Node.TEXT_NODE) {
				let text = /** @type {Text} */ (node).data.replace(/\s+/g, ' ');
				if (text.length > left) {
					text = text.slice(0, left).replace(/\s+\S*$/, '');
					cut = true;
					left = 0;
				} else {
					left -= text.length;
				}
				if (text) {
					into.push(text);
				}
				return;
			}
			if (node.nodeType !== Node.ELEMENT_NODE) {
				return;
			}
			const element = /** @type {Element} */ (node);
			if (skip(element)) {
				return;
			}
			const name = element.localName;
			if (name === 'br') {
				into.push(' ');
			} else if (BLOCKS.has(name) && element !== root) {
				newParagraph();
				element.childNodes.forEach((child) => add(child, result[result.length - 1]));
				newParagraph();
			} else if (name === 'a') {
				/** @type {RichNode[]} */
				const children = [];
				element.childNodes.forEach((child) => add(child, children));
				const to = destination(element);
				if (to && children.length) {
					into.push({ tag: 'a', link: to, children });
				} else {
					into.push(...children);
				}
			} else if (EMPHASIS[name]) {
				/** @type {RichNode[]} */
				const children = [];
				element.childNodes.forEach((child) => add(child, children));
				if (children.length) {
					into.push({ tag: EMPHASIS[name], children });
				}
			} else {
				element.childNodes.forEach((child) => add(child, into));
			}
		}

		function newParagraph() {
			if (result[result.length - 1].length) {
				result.push([]);
			}
		}

		add(root, result[0]);
		const filled = result.filter((paragraph) => paragraph.some(hasText));
		if (cut && filled.length) {
			filled[filled.length - 1].push('…');
		}
		return filled;
	}

	/** @param {RichNode} node @returns {boolean} */
	function hasText(node) {
		return typeof node === 'string' ? node.trim() !== '' : node.children.some(hasText);
	}

	// Fixed layouts, such as a PDF's pages: every page of the book is laid out
	// at once, at the size the publication gives it, so the reader can scroll
	// through the whole book and the pages never move when one arrives. Pages
	// are asked for as they come close to the screen, up to `ahead` screens
	// forward and `behind` back, as images are, and drawn only within a screen
	// of it, since a drawn page holds far more memory than its file.
	const PDF = 'application/pdf';
	const PAGE_STYLE = `
.lum-page { overflow: hidden; --scale-round-x: 1px; --scale-round-y: 1px; }
.lum-page > canvas { position: absolute; inset: 0; width: 100%; height: 100%; }
.textLayer { position: absolute; inset: 0; overflow: clip; line-height: 1; text-align: initial; transform-origin: 0 0; forced-color-adjust: none; -webkit-text-size-adjust: none; text-size-adjust: none; z-index: 0; mix-blend-mode: multiply;
	--min-font-size: 1; --text-scale-factor: calc(var(--total-scale-factor) * var(--min-font-size)); --min-font-size-inv: calc(1 / var(--min-font-size)); }
.textLayer :is(span, br) { color: transparent; position: absolute; white-space: pre; cursor: text; transform-origin: 0% 0%; }
.textLayer > :not(.markedContent), .textLayer .markedContent span:not(.markedContent) { z-index: 1; --font-height: 0; font-size: calc(var(--text-scale-factor) * var(--font-height)); --scale-x: 1; --rotate: 0deg; transform: rotate(var(--rotate)) scaleX(var(--scale-x)) scale(var(--min-font-size-inv)); }
.textLayer .markedContent { display: contents; }
.textLayer ::selection { background: color-mix(in srgb, AccentColor, transparent 50%); color: transparent; }
.textLayer br::selection { background: transparent; }
.textLayer .endOfContent { display: block; position: absolute; inset: 100% 0 0; z-index: 0; cursor: default; user-select: none; }`;

	/**
	 * @typedef {{id: string, mediaType: string, element: HTMLElement, blob: Blob | null,
	 *   requested: boolean, drawnWidth: number, drawing: object | null, text: FlatText | null}} FixedPage
	 */

	let fixed = false;
	/** @type {FixedPage[]} */
	let pages = [];
	/** When turning pages, the first of the pages on screen, which come `columns` at a time. */
	let current = 0;
	/** @type {Promise<any> | null} */
	let pdfjs = null;

	/**
	 * @param {{pages: {id: string, mediaType: string, width: number, height: number}[],
	 *   settings: Settings, target: Target, library?: Blob, worker?: Blob}} message
	 */
	function showPages(message) {
		fixed = true;
		if (message.library && message.worker) {
			loadPdfjs(message.library, message.worker);
		}
		const style = document.createElement('style');
		style.textContent = PAGE_STYLE;
		document.head.append(style);
		applySettings(message.settings);
		const container = document.createElement('div');
		container.className = 'lum-pages';
		pages = message.pages.map((page) => {
			const element = document.createElement('div');
			element.className = 'lum-page';
			element.style.setProperty('--width', String(page.width || 816));
			element.style.setProperty('--height', String(page.height || 1056));
			container.append(element);
			return { ...page, element, blob: null, requested: false, drawnWidth: 0, drawing: null, text: null };
		});
		document.body.replaceChildren(container);
		shown = true;
		goToTarget(message.target);
	}

	// PDF.js comes from the interface, which bundles it, as blobs of this
	// frame's own origin, since a frame of an opaque origin may not run a
	// module from another one. Nor may it start a worker, even from its own
	// blobs, so PDF.js parses here: importing its worker first makes it use
	// that instead of a Worker. The frame runs apart from the interface's
	// page, which never waits for it.
	/**
	 * @param {Blob} library
	 * @param {Blob} worker
	 */
	function loadPdfjs(library, worker) {
		pdfjs ??= import(URL.createObjectURL(worker)).then(() => import(URL.createObjectURL(library)));
	}

	/** @param {Target} target */
	function goToPage(target) {
		const index =
			target === 'start'
				? 0
				: target === 'end'
					? pages.length - 1
					: 'unit' in target
						? Math.max(0, pages.findIndex((page) => page.id === target.unit))
						: current;
		const at = typeof target === 'object' && 'at' in target ? (target.at ?? 0) : 0;
		if (flow === 'paged') {
			turnToPage(index);
			return;
		}
		const s = scroller();
		if (target === 'end') {
			s.scrollTop = s.scrollHeight;
		} else {
			const box = boundsOf(index);
			s.scrollTop = box.top + at * box.height;
		}
		refreshPages();
		report();
	}

	/** @param {number} index */
	function turnToPage(index) {
		const shownIndex = Math.min(Math.max(index, 0), pages.length - 1);
		current = shownIndex - (shownIndex % columns);
		pages.forEach((page, i) =>
			page.element.classList.toggle('lum-current', i >= current && i <= lastTurned())
		);
		refreshPages();
		report();
	}

	/** The last of the pages on screen when turning pages. */
	function lastTurned() {
		return Math.min(current + columns, pages.length) - 1;
	}

	/** Where a page lies in the document, measured from its top. */
	/** @param {number} index */
	function boundsOf(index) {
		const rect = pages[index].element.getBoundingClientRect();
		return { top: rect.top + scroller().scrollTop, height: Math.max(rect.height, 1) };
	}

	// Asks for the pages near the screen, draws those closest to it, and lets
	// the others go. Pages are asked for and drawn from those on screen
	// outwards, forward first, so a page the reader waits for never queues
	// behind the ones fetched ahead.
	function refreshPages() {
		const near = nearbyPages();
		/** @type {string[]} */
		const needed = [];
		pages.forEach((page, i) => {
			if (i < near.fetch[0] || i > near.fetch[1]) {
				release(page);
				page.blob = null;
				page.requested = false;
			} else if (i < near.draw[0] || i > near.draw[1]) {
				release(page);
			}
		});
		for (const i of outwards(near.shown, near.fetch)) {
			const page = pages[i];
			if (!page.blob && !page.requested) {
				page.requested = true;
				needed.push(page.id);
			}
			if (i >= near.draw[0] && i <= near.draw[1] && page.blob && page.drawnWidth !== page.element.clientWidth) {
				draw(page);
			}
		}
		if (needed.length > 0) {
			post({ type: 'need-pages', ids: needed });
		}
	}

	/** The ranges of pages on screen, to fetch and to draw, as first and last indexes. */
	function nearbyPages() {
		if (flow === 'paged') {
			return {
				shown: [current, lastTurned()],
				fetch: [current - behind, lastTurned() + ahead],
				draw: [current - columns, lastTurned() + columns]
			};
		}
		const s = scroller();
		const screen = window.innerHeight;
		/** @param {number} top @param {number} bottom */
		const within = (top, bottom) => [pageAt(top), pageAt(bottom)];
		return {
			shown: within(s.scrollTop, s.scrollTop),
			fetch: within(s.scrollTop - behind * screen, s.scrollTop + (ahead + 1) * screen),
			draw: within(s.scrollTop - screen, s.scrollTop + 2 * screen)
		};
	}

	/**
	 * The indexes of a range, from the pages on screen outwards: those, the
	 * next, the one before, and so on.
	 * @param {number[]} shown
	 * @param {number[]} range
	 */
	function outwards([firstShown, lastShown], [first, last]) {
		const from = Math.max(first, 0);
		const to = Math.min(last, pages.length - 1);
		const indexes = [];
		for (let i = firstShown; i <= lastShown; i++) {
			indexes.push(i);
		}
		for (let distance = 1; lastShown + distance <= to || firstShown - distance >= from; distance++) {
			if (lastShown + distance <= to) {
				indexes.push(lastShown + distance);
			}
			if (firstShown - distance >= from) {
				indexes.push(firstShown - distance);
			}
		}
		return indexes;
	}

	/** The page at a height of the document, the nearest one past either end. */
	/** @param {number} y */
	function pageAt(y) {
		const index = firstIndex(pages.length, (i) => {
			const box = boundsOf(i);
			return box.top + box.height > y;
		});
		return Math.min(index, pages.length - 1);
	}

	/** @param {FixedPage} page */
	async function draw(page) {
		const width = page.element.clientWidth;
		const blob = page.blob;
		if (!pdfjs || !blob || width === 0 || page.mediaType !== PDF) {
			return;
		}
		const drawing = {};
		page.drawing = drawing;
		page.drawnWidth = width;
		/** @type {any} */
		let task = null;
		try {
			const lib = await pdfjs;
			task = lib.getDocument({
				data: new Uint8Array(await blob.arrayBuffer()),
				enableXfa: false,
				useSystemFonts: false,
				BinaryDataFactory: InterfaceFiles,
				wasmUrl: 'lum:/',
				standardFontDataUrl: 'lum:/',
				cMapUrl: 'lum:/'
			});
			const pdfPage = await (await task.promise).getPage(1);
			const viewport = pdfPage.getViewport({ scale: width / pdfPage.getViewport({ scale: 1 }).width });
			const ratio = window.devicePixelRatio || 1;
			const canvas = document.createElement('canvas');
			canvas.width = Math.floor(viewport.width * ratio);
			canvas.height = Math.floor(viewport.height * ratio);
			await pdfPage.render({ canvas, viewport, transform: [ratio, 0, 0, ratio, 0, 0] }).promise;
			const text = document.createElement('div');
			text.className = 'textLayer';
			await new lib.TextLayer({ textContentSource: pdfPage.streamTextContent(), container: text, viewport }).render();
			if (page.drawing !== drawing) {
				canvas.width = 0;
				return;
			}
			page.element.style.setProperty('--total-scale-factor', String(viewport.scale));
			release(page);
			page.drawing = drawing;
			page.drawnWidth = width;
			page.element.replaceChildren(canvas, text);
			page.text = flatten(text);
			paint();
		} catch {
			// A page PDF.js cannot draw stays blank; the others still show.
		} finally {
			task?.destroy();
		}
	}

	// PDF.js asks for the files it needs (image decoders, fonts a PDF names
	// without embedding, CMaps) through this class, which asks the interface
	// for them instead of fetching their URLs.
	/** @type {Map<number, (bytes: Uint8Array | undefined) => void>} */
	const waitingData = new Map();
	let dataRequests = 0;

	class InterfaceFiles {
		/** @param {{kind: string, filename: string}} file */
		fetch({ kind, filename }) {
			const request = ++dataRequests;
			return new Promise((resolve, reject) => {
				waitingData.set(request, (bytes) =>
					bytes ? resolve(bytes) : reject(new Error(`No ${kind} named ${filename}`))
				);
				post({ type: 'need-data', request, kind, filename });
			});
		}
	}

	/**
	 * @param {number} request
	 * @param {Uint8Array | undefined} bytes
	 */
	function dataArrived(request, bytes) {
		waitingData.get(request)?.(bytes);
		waitingData.delete(request);
	}

	/** @param {FixedPage} page */
	function release(page) {
		for (const canvas of page.element.querySelectorAll('canvas')) {
			canvas.width = 0;
		}
		page.element.replaceChildren();
		page.text = null;
		for (const { id, unit } of annotations) {
			if (unit === page.id) {
				ranges.delete(id);
			}
		}
		page.drawing = null;
		page.drawnWidth = 0;
	}

	/**
	 * @param {string} id
	 * @param {Blob | undefined} blob
	 */
	function pageArrived(id, blob) {
		const page = pages.find((page) => page.id === id);
		if (page && page.requested && blob) {
			page.blob = blob;
			refreshPages();
		}
	}

	// When turning pages, the place goes from the first page on screen to the end
	// of the last. When scrolling, it is the page at the top of the screen, and
	// how far into it the screen starts and ends; at the bottom of the book, the
	// last page.
	function pagePosition() {
		if (flow === 'paged') {
			return {
				unit: pages[current]?.id,
				last: pages[lastTurned()]?.id,
				at: 0,
				end: 1,
				page: current + 1,
				pages: pages.length
			};
		}
		const s = scroller();
		const bottom = s.scrollTop + window.innerHeight;
		const index = bottom >= s.scrollHeight - 1 ? pages.length - 1 : pageAt(s.scrollTop);
		const box = boundsOf(index);
		/** @param {number} y */
		const share = (y) => Math.min(1, Math.max(0, (y - box.top) / box.height));
		const unit = pages[index]?.id;
		return { unit, last: unit, at: share(s.scrollTop), end: share(bottom) };
	}

	// Highlights are painted with the CSS Custom Highlight API, which colors
	// ranges of text without adding elements to the book: an element would
	// shift the numbers every EPUB CFI counts. The notes on them are drawn by
	// the interface, beside the frame, so nothing a user wrote enters the
	// book's document; the frame tells it where on the screen each one goes.

	/**
	 * What the interface tells the frame of an annotation: marked ones have
	 * their place on the screen reported, and colors are their collections', in
	 * hexadecimal and in the order the highlight was put in them.
	 * @typedef {{id: string, unit: string, bookmark: boolean, own: boolean, marked: boolean,
	 *   colors: string[], cfi: string, exact: string, prefix: string, suffix: string, at: number}} Annotation
	 */

	/** @type {Annotation[]} */
	let annotations = [];
	/** Where each annotation is, or null for one whose passage cannot be found.
	 * @type {Map<string, Range | null>} */
	const ranges = new Map();
	/** @type {string | null} */
	let emphasized = null;
	let shownUnit = '';

	/**
	 * The text under an element as a reader sees it, with its runs of white
	 * space collapsed and a space between lines and blocks, and the place of
	 * each of its characters.
	 * @typedef {{text: string, nodes: Text[], offsets: number[]}} FlatText
	 */

	/** @type {FlatText | null} */
	let shownText = null;

	/** @param {Element} root @returns {FlatText} */
	function flatten(root) {
		/** @type {Text[]} */
		const nodes = [];
		/** @type {number[]} */
		const offsets = [];
		let text = '';
		let gap = false;
		const walker = document.createTreeWalker(root, NodeFilter.SHOW_ELEMENT | NodeFilter.SHOW_TEXT);
		for (let node = walker.nextNode(); node; node = walker.nextNode()) {
			if (node.nodeType === Node.ELEMENT_NODE) {
				const name = /** @type {Element} */ (node).localName;
				gap ||= name === 'br' || BLOCKS.has(name);
				continue;
			}
			if (node.parentElement?.localName === 'style') {
				continue;
			}
			const { data } = /** @type {Text} */ (node);
			for (let i = 0; i < data.length; i++) {
				if (/\s/.test(data[i])) {
					gap = true;
					continue;
				}
				if (gap && text) {
					text += ' ';
					nodes.push(/** @type {Text} */ (node));
					offsets.push(i);
				}
				gap = false;
				text += data[i];
				nodes.push(/** @type {Text} */ (node));
				offsets.push(i);
			}
		}
		return { text, nodes, offsets };
	}

	/** The text of a unit on screen, or null while it is not drawn. */
	/** @param {string} unit */
	function textOfUnit(unit) {
		if (fixed) {
			return pages.find((page) => page.id === unit)?.text ?? null;
		}
		if (unit !== shownUnit) {
			return null;
		}
		return (shownText ??= flatten(document.body));
	}

	/**
	 * The characters of flat a range covers, as first and past-the-last
	 * indexes, without the spaces around them.
	 * @param {FlatText} flat
	 * @param {Range} range
	 */
	function covered({ text, nodes, offsets }, range) {
		let start = firstIndex(text.length, (i) => range.comparePoint(nodes[i], offsets[i]) >= 0);
		let end = firstIndex(text.length, (i) => range.comparePoint(nodes[i], offsets[i] + 1) > 0);
		while (start < end && text[start] === ' ') start++;
		while (end > start && text[end - 1] === ' ') end--;
		return { start, end };
	}

	/**
	 * @param {FlatText} flat
	 * @param {number} start
	 * @param {number} end
	 */
	function rangeOf({ nodes, offsets }, start, end) {
		const range = document.createRange();
		range.setStart(nodes[start], offsets[start]);
		range.setEnd(nodes[end - 1], offsets[end - 1] + 1);
		return range;
	}

	/**
	 * Takes the annotations the interface sends, and finds again those whose
	 * passage changed, as when their user stretched or narrowed it elsewhere.
	 * @param {Annotation[]} next
	 */
	function updateAnnotations(next) {
		const before = new Map(annotations.map((annotation) => [annotation.id, annotation]));
		const moved = next.filter(({ id, cfi, exact }) => {
			const was = before.get(id);
			return was && (was.cfi !== cfi || was.exact !== exact);
		});
		for (const { id } of moved) {
			ranges.delete(id);
		}
		annotations = next;
		const adjusted = adjusting;
		if (adjusted && !next.some(({ id }) => id === adjusted.id)) {
			stopAdjusting();
		} else if (adjusted?.found && moved.some(({ id }) => id === adjusted.id)) {
			adjust(adjusted.id);
			return;
		}
		paint();
	}

	function paint() {
		for (const annotation of annotations) {
			if (!ranges.has(annotation.id)) {
				const flat = textOfUnit(annotation.unit);
				if (flat) {
					ranges.set(annotation.id, find(annotation, flat));
				}
			}
		}
		const flatAdjusted = adjusting && textOfUnit(adjusting.unit);
		if (adjusting && flatAdjusted) {
			ranges.set(adjusting.id, rangeOf(flatAdjusted, adjusting.start, adjusting.end));
		}
		/** @type {Map<string, Range[]>} */
		const painted = new Map();
		for (const [unit, spans] of spansByUnit()) {
			const flat = textOfUnit(unit);
			if (flat) {
				fill(spans, flat, painted);
				underline(spans, flat, painted);
			}
		}
		const emphasis = emphasized === null ? null : ranges.get(emphasized);
		if (emphasis) {
			painted.set('lum-emphasized', [emphasis]);
		}
		register(painted);
		reportMarks();
		placeHandles();
	}

	/**
	 * A highlight and the characters of its unit it covers.
	 * @typedef {{annotation: Annotation, start: number, end: number}} Span
	 */

	/** The highlights found in each unit drawn, by where they start, the longest first. */
	function spansByUnit() {
		/** @type {Map<string, Span[]>} */
		const units = new Map();
		for (const annotation of annotations) {
			const range = ranges.get(annotation.id);
			const flat = range && !annotation.bookmark ? textOfUnit(annotation.unit) : null;
			if (!range || !flat) {
				continue;
			}
			const { start, end } = covered(flat, range);
			if (start < end) {
				const spans = units.get(annotation.unit) ?? [];
				spans.push({ annotation, start, end });
				units.set(annotation.unit, spans);
			}
		}
		for (const spans of units.values()) {
			spans.sort((a, b) => a.start - b.start || b.end - a.end);
		}
		return units;
	}

	/**
	 * Fills each stretch of text with the color of the highlight on top there.
	 * Filling with all of them would mix their colors into one that is none of
	 * theirs, and darken the text's background with every highlight added.
	 * @param {Span[]} spans
	 * @param {FlatText} flat
	 * @param {Map<string, Range[]>} painted
	 */
	function fill(spans, flat, painted) {
		const edges = [...new Set(spans.flatMap(({ start, end }) => [start, end]))].sort((a, b) => a - b);
		let next = 0;
		/** @type {Span[]} */
		let here = [];
		for (let i = 0; i < edges.length - 1; i++) {
			here = here.filter(({ end }) => end > edges[i]);
			while (next < spans.length && spans[next].start === edges[i]) here.push(spans[next++]);
			if (here.length > 0) {
				const top = here.reduce((top, span) => (above(span.annotation, top.annotation) < 0 ? span : top));
				add(painted, fillOf(top.annotation), stretchOf(flat, edges[i], edges[i + 1]));
			}
		}
	}

	/**
	 * The range of a stretch that may start or end at a space, unlike a whole
	 * highlight. A space is kept at the place of the character after it, which
	 * belongs to the next stretch.
	 * @param {FlatText} flat
	 * @param {number} start
	 * @param {number} end
	 */
	function stretchOf(flat, start, end) {
		const { text, nodes, offsets } = flat;
		const range = rangeOf(flat, start, end);
		if (text[start] === ' ') {
			range.setStart(nodes[start - 1], offsets[start - 1] + 1);
		}
		if (text[end - 1] === ' ') {
			range.setEnd(nodes[end], offsets[end]);
		}
		return range;
	}

	/**
	 * Which of two highlights lies on top: the shorter, which the other would
	 * hide, then the user's own, then the last one made, as ids grow with time.
	 * @param {Annotation} a
	 * @param {Annotation} b
	 */
	function above(a, b) {
		return a.exact.length - b.exact.length || Number(b.own) - Number(a.own) || (a.id < b.id ? 1 : -1);
	}

	/**
	 * @param {Map<string, Range[]>} painted
	 * @param {string} name
	 * @param {Range} range
	 */
	function add(painted, name, range) {
		painted.set(name, [...(painted.get(name) ?? []), range]);
	}

	/** @param {Annotation} annotation */
	function fillOf({ own, colors }) {
		const color = colors[0] ?? '';
		if (!own) {
			return 'lum-others';
		}
		if (!COLOR.test(color)) {
			return 'lum-own';
		}
		const name = `lum-collection-${color.slice(1)}`;
		style(name, `background-color: ${color}${marker.alpha}`);
		return name;
	}

	const COLOR = /^#[0-9a-f]{6}$/;
	const ALPHA = /^[0-9a-f]{2}$/;
	const OTHERS = '#4a90c2';
	/** As many lines as fit between two lines of text. */
	const LINES = 3;

	/**
	 * The ink of a highlight, the same mark in every theme: a translucent fill
	 * in its first group's color, a line under it for each group more, and a
	 * line under each that overlaps another, each on a line of its own. The
	 * theme chooses only the tone: own is the color of the user's highlights in
	 * no group, and alpha the opacity of a group's fill, in hexadecimal.
	 * @typedef {{own: string, alpha: string}} Marker
	 */

	/** @type {Marker} */
	let marker = { own: '#d9a400', alpha: '59' };

	/** @param {unknown} value @returns {Marker} */
	function markerOf(value) {
		const given = /** @type {Partial<Marker>} */ (value ?? {});
		return {
			own: typeof given.own === 'string' && COLOR.test(given.own) ? given.own : '#d9a400',
			alpha: typeof given.alpha === 'string' && ALPHA.test(given.alpha) ? given.alpha : '59'
		};
	}

	/**
	 * Underlines every highlight that overlaps another, from its start to its
	 * end and each on a line of its own, so all of them can be told apart, and
	 * a highlight in several collections once for each collection after the
	 * first, whose color its fill already shows.
	 * @param {Span[]} spans
	 * @param {FlatText} flat
	 * @param {Map<string, Range[]>} painted
	 */
	function underline(spans, flat, painted) {
		/** @typedef {Span & {color: string, nth: number, line: number, overlaps: boolean}} Placed */
		/** @type {Placed[]} */
		const placed = [];
		/** @type {Placed[]} */
		let here = [];
		for (const span of spans.flatMap(inEachColor)) {
			here = here.filter(({ end }) => end > span.start);
			const taken = new Set(here.map(({ line }) => line));
			let line = 0;
			while (taken.has(line)) line++;
			const others = here.filter((other) => other.annotation !== span.annotation);
			for (const other of others) {
				other.overlaps = true;
			}
			const added = { ...span, line, overlaps: others.length > 0 };
			here.push(added);
			placed.push(added);
		}
		for (const { annotation, color, nth, start, end, line, overlaps } of placed) {
			if ((overlaps || nth > 0) && line < LINES) {
				add(painted, lineOf(annotation.own, color, line), rangeOf(flat, start, end));
			}
		}
	}

	/** @param {Span} span */
	function inEachColor(span) {
		const { colors } = span.annotation;
		return colors.length > 0
			? colors.map((color, nth) => ({ ...span, color, nth }))
			: [{ ...span, color: '', nth: 0 }];
	}

	/**
	 * @param {boolean} own
	 * @param {string} color
	 * @param {number} line
	 */
	function lineOf(own, color, line) {
		const shown = own ? (COLOR.test(color) ? color : marker.own) : OTHERS;
		const name = `lum-line-${line}-${shown.slice(1)}`;
		const [thickness, first, step] = [0.1, 0.12, 0.15];
		style(
			name,
			`text-decoration: underline ${thickness}em ${shown}; text-underline-offset: ${(first + line * step).toFixed(2)}em`
		);
		return name;
	}

	// Each color is a highlight of its own, whose rule is written when the
	// first annotation that needs it arrives.
	const highlightStyles = new CSSStyleSheet();
	document.adoptedStyleSheets = [highlightStyles];
	/** @type {Set<string>} */
	const styled = new Set();

	/** Drops every rule written, so the next paint writes them as the theme now marks highlights. */
	function forgetStyles() {
		while (highlightStyles.cssRules.length > 0) {
			highlightStyles.deleteRule(0);
		}
		styled.clear();
	}

	/**
	 * @param {string} name
	 * @param {string} declarations
	 */
	function style(name, declarations) {
		if (!styled.has(name)) {
			styled.add(name);
			highlightStyles.insertRule(`::highlight(${name}) { ${declarations}; }`);
		}
	}

	/** @param {Map<string, Range[]>} painted */
	function register(painted) {
		if (!('highlights' in CSS)) {
			return;
		}
		CSS.highlights.clear();
		for (const [name, found] of painted) {
			const highlight = new Highlight(...found);
			highlight.priority = name === 'lum-emphasized' ? 1 : 0;
			CSS.highlights.set(name, highlight);
		}
	}

	/**
	 * Where an annotation is: at its CFI when the passage there still reads
	 * the same, else where its text is found.
	 * @param {Annotation} annotation
	 * @param {FlatText} flat
	 */
	function find(annotation, flat) {
		if (annotation.bookmark) {
			const point =
				(annotation.cfi ? pointOfCfi(annotation.cfi) : null) ??
				(annotation.exact && !fixed ? pointOfText(annotation.exact) : null);
			return point && rangeAt(point);
		}
		const byCfi = annotation.cfi ? rangeOfCfi(annotation.cfi) : null;
		if (byCfi) {
			const { start, end } = covered(flat, byCfi);
			if (flat.text.slice(start, end) === annotation.exact) {
				return byCfi;
			}
		}
		return rangeOfQuote(annotation, flat);
	}

	/** @param {Point} point */
	function rangeAt({ node, offset }) {
		const range = document.createRange();
		range.setStart(node, offset);
		range.setEnd(node, Math.min(offset + 1, node.data.length));
		return range;
	}

	/** @param {string} cfi */
	function rangeOfCfi(cfi) {
		const [from, to] = endsOfCfi(cfi);
		const start = pointOfCfi(from);
		// The end is found through the last character of the passage, since
		// the end of a run of text is no character of it.
		const last = pointOfCfi(to.replace(/:(\d+)$/, (_, offset) => `:${Math.max(0, offset - 1)}`));
		if (!start || !last) {
			return null;
		}
		const range = document.createRange();
		range.setStart(start.node, start.offset);
		range.setEnd(last.node, last.offset + 1);
		return range;
	}

	/**
	 * The two ends of a CFI range, "parent,start,end", or the same point twice
	 * for a CFI of a single place.
	 * @param {string} cfi
	 */
	function endsOfCfi(cfi) {
		const [parent, start = '', end = start] = cfi.match(/(?:\^.|[^,^])+/g) ?? [''];
		return [parent + start, parent + end];
	}

	/**
	 * @param {Point} start
	 * @param {Point} end
	 */
	function cfiOfRange(start, end) {
		const steps = [start, end].map(
			(point) => cfiOf(point).match(/\/\d+(?:\[(?:\^.|[^\]^])*\])?(?::\d+)?/g) ?? []
		);
		const limit = Math.min(steps[0].length, steps[1].length) - 1;
		let shared = 0;
		while (shared < limit && steps[0][shared] === steps[1][shared]) shared++;
		return [
			steps[0].slice(0, shared).join(''),
			steps[0].slice(shared).join(''),
			steps[1].slice(shared).join('')
		].join(',');
	}

	/**
	 * Where a passage is, as a W3C TextQuoteSelector finds it: of the places
	 * that read like it, the one whose surroundings read most like its own.
	 * @param {Annotation} annotation
	 * @param {FlatText} flat
	 */
	function rangeOfQuote({ exact, prefix, suffix }, flat) {
		let best = -1;
		let bestScore = -1;
		for (let at = flat.text.indexOf(exact); exact && at >= 0; at = flat.text.indexOf(exact, at + 1)) {
			let score = 0;
			while (score < prefix.length && flat.text[at - 1 - score] === prefix[prefix.length - 1 - score]) score++;
			for (let i = 0; i < suffix.length && flat.text[at + exact.length + i] === suffix[i]; i++) score++;
			if (score > bestScore) {
				best = at;
				bestScore = score;
			}
		}
		return best < 0 ? null : rangeOf(flat, best, best + exact.length);
	}

	/** Tells the interface where the marked annotations on screen are: the column each is in, and that column's edges. */
	function reportMarks() {
		if (!shown) {
			return;
		}
		const marks = [];
		for (const annotation of annotations) {
			if (!annotation.marked) {
				continue;
			}
			const range = ranges.get(annotation.id);
			const rect = range && hasPageOnScreen(annotation.unit) ? firstOnScreen(range) : null;
			if (rect || (annotation.bookmark && !range && placeOnScreen(annotation))) {
				const column = fixed ? pageColumn(annotation.unit) : textColumn(rect);
				marks.push({
					id: annotation.id,
					top: rect?.top ?? 0,
					bottom: range && rect ? bottomInColumn(range, rect, column.column) : (rect?.bottom ?? 0),
					...column
				});
			}
		}
		post({ type: 'marks', marks });
	}

	// When turning pages, the pages of a fixed layout lie over one another, and
	// only those turned to show.
	/** @param {string} unit */
	function hasPageOnScreen(unit) {
		return (
			!fixed ||
			flow === 'scrolled' ||
			pages.slice(current, current + columns).some((page) => page.id === unit)
		);
	}

	/**
	 * Where a passage ends in the column it starts in, so the line drawn in the
	 * margin beside a note runs along the whole of it there.
	 * @param {Range} range
	 * @param {DOMRect} first
	 * @param {number} column
	 */
	function bottomInColumn(range, first, column) {
		let bottom = first.bottom;
		for (const rect of rectsOnScreen(range)) {
			if (!fixed && textColumn(rect).column === column && rect.bottom > bottom) {
				bottom = rect.bottom;
			}
		}
		return bottom;
	}

	/** @param {Range} range */
	function firstOnScreen(range) {
		return rectsOnScreen(range)[0] ?? null;
	}

	/** @param {Range} range */
	function rectsOnScreen(range) {
		return [...range.getClientRects()].filter(
			(rect) =>
				rect.width > 0 &&
				rect.right > 0 &&
				rect.left < window.innerWidth &&
				rect.bottom > 0 &&
				rect.top < window.innerHeight
		);
	}

	/**
	 * The lines of a passage on screen, starting where the first does, so what
	 * opens over the passage goes under or above it and leaves it in sight.
	 * @param {Range} range
	 */
	function linesOnScreen(range) {
		const rects = rectsOnScreen(range);
		if (rects.length === 0) {
			return null;
		}
		return {
			left: rects[0].left,
			top: Math.min(...rects.map((rect) => rect.top)),
			right: rects[0].right,
			bottom: Math.max(...rects.map((rect) => rect.bottom))
		};
	}

	/**
	 * Takes the reader to an annotation's passage, as moving between them from
	 * the keyboard does, makes it stand out and tells where it is on screen.
	 * @param {string} id
	 * @param {Target} target
	 */
	function reveal(id, target) {
		const range = ranges.get(id);
		const rect = range?.getClientRects()[0];
		if (range && rect) {
			keepInView(range.startContainer, rect);
		} else {
			goToTarget(target);
		}
		emphasized = id;
		paint();
		post({ type: 'revealed', id, rect: range ? linesOnScreen(range) : null });
	}

	/** Whether a place without text, such as a page of images, is on screen. */
	/** @param {Annotation} annotation */
	function placeOnScreen({ unit, at }) {
		if (fixed && flow === 'paged') {
			return hasPageOnScreen(unit);
		}
		const place = position();
		const here = 'unit' in place ? place.unit : shownUnit;
		return unit === here && at >= place.at - 1e-4 && (at < place.end - 1e-4 || place.end >= 1);
	}

	/** Each page of a fixed layout is a column of the screen. */
	/** @param {string} unit */
	function pageColumn(unit) {
		const index = pages.findIndex((page) => page.id === unit);
		const { left, right } = pages[index].element.getBoundingClientRect();
		return { column: flow === 'paged' ? index - current : 0, left, right };
	}

	/** @param {DOMRect | null} rect */
	function textColumn(rect) {
		const width = window.innerWidth / columns;
		const middle = rect ? (rect.left + rect.right) / 2 : 0;
		const column = Math.min(Math.max(Math.floor(middle / width), 0), columns - 1);
		return { column, left: column * width, right: (column + 1) * width };
	}

	/**
	 * The highlights at a point of the screen, the one on top first.
	 * @param {number} x
	 * @param {number} y
	 */
	function annotationsAt(x, y) {
		return annotations
			.filter(({ id, unit, bookmark }) => {
				const range = ranges.get(id);
				return (
					range &&
					!bookmark &&
					hasPageOnScreen(unit) &&
					rectsOnScreen(range).some(
						(rect) => x >= rect.left && x <= rect.right && y >= rect.top && y <= rect.bottom
					)
				);
			})
			.sort(above);
	}

	// A selection is reported once it settles: after the mouse button is
	// released, or when a finger's handles or the keyboard rest.
	const SELECTION_DELAY = 250;
	const CONTEXT_LENGTH = 32;
	let selected = false;
	let dragging = false;
	// A tap leaves the caret where it touched, after the page it turned: that
	// caret is no place the reader moved to, and must not turn the page back.
	let touching = false;
	/** @type {ReturnType<typeof setTimeout> | undefined} */
	let selectionTimer;

	function selecting() {
		return window.getSelection()?.isCollapsed === false;
	}

	document.addEventListener('selectionchange', selectionSettles);
	document.addEventListener('pointerdown', (event) => {
		dragging = event.pointerType === 'mouse';
		touching = event.pointerType === 'touch';
	});
	document.addEventListener('keydown', () => (touching = false), true);
	for (const end of ['pointerup', 'pointercancel']) {
		window.addEventListener(end, () => {
			dragging = false;
			selectionSettles();
		});
	}

	function selectionSettles() {
		clearTimeout(selectionTimer);
		selectionTimer = setTimeout(reportSelection, SELECTION_DELAY);
	}

	function reportSelection() {
		if (dragging) {
			return;
		}
		const passage = shown ? selectedPassage() : null;
		if (passage) {
			selected = true;
			post({ type: 'selected', ...passage });
		} else if (selected) {
			selected = selecting();
			post({ type: 'unselected' });
		}
	}

	/** The passage selected, or null when none is on screen. */
	function selectedPassage() {
		const selection = window.getSelection();
		if (!selection || selection.isCollapsed || selection.rangeCount === 0) {
			return null;
		}
		const range = selection.getRangeAt(0);
		const unit = fixed ? pageSelected(range) : shownUnit;
		const flat = unit === null ? null : textOfUnit(unit);
		if (unit === null || !flat) {
			return null;
		}
		const { start, end } = covered(flat, range);
		if (start >= end) {
			return null;
		}
		const passage = passageOf(unit, flat, start, end);
		return passage.rect ? passage : null;
	}

	/**
	 * What the interface keeps of a passage of a unit, and where it is on
	 * screen, with no rect when none of it is.
	 * @param {string} unit
	 * @param {FlatText} flat
	 * @param {number} start
	 * @param {number} end
	 */
	function passageOf(unit, flat, start, end) {
		const passage = rangeOf(flat, start, end);
		return {
			unit,
			rect: linesOnScreen(passage),
			at: fixed ? shareOfPage(unit, passage) : start / flat.text.length,
			cfi: fixed
				? ''
				: cfiOfRange(
						{ node: flat.nodes[start], offset: flat.offsets[start] },
						{ node: flat.nodes[end - 1], offset: flat.offsets[end - 1] + 1 }
					),
			exact: flat.text.slice(start, end),
			prefix: flat.text.slice(Math.max(0, start - CONTEXT_LENGTH), start),
			suffix: flat.text.slice(end, end + CONTEXT_LENGTH),
			...highlightsOver(unit, flat, start, end)
		};
	}

	/**
	 * The highlights that mark the very passage selected, and those that mark
	 * a part of it, so the interface can offer them instead of a new one.
	 * @param {string} unit
	 * @param {FlatText} flat
	 * @param {number} start
	 * @param {number} end
	 */
	function highlightsOver(unit, flat, start, end) {
		/** @type {string[]} */
		const same = [];
		/** @type {string[]} */
		const overlapping = [];
		for (const annotation of annotations) {
			const range = ranges.get(annotation.id);
			if (annotation.bookmark || annotation.unit !== unit || !range) {
				continue;
			}
			const marked = covered(flat, range);
			if (marked.start === start && marked.end === end) {
				same.push(annotation.id);
			} else if (marked.start < end && marked.end > start) {
				overlapping.push(annotation.id);
			}
		}
		return { same, overlapping };
	}

	/**
	 * The first page a selection holds text of. A selection that runs into
	 * the next page keeps only its part on this one, since an annotation
	 * belongs to one unit.
	 * @param {Range} range
	 */
	function pageSelected(range) {
		const page = pages.find((page) => {
			if (!page.text || !hasPageOnScreen(page.id) || !range.intersectsNode(page.element)) {
				return false;
			}
			const { start, end } = covered(page.text, range);
			return start < end;
		});
		return page?.id ?? null;
	}

	/**
	 * @param {string} unit
	 * @param {Range} range
	 */
	function shareOfPage(unit, range) {
		const page = pages.find((page) => page.id === unit);
		const box = page?.element.getBoundingClientRect();
		const top = range.getBoundingClientRect().top;
		return box ? Math.min(1, Math.max(0, (top - box.top) / Math.max(box.height, 1))) : 0;
	}

	// A highlight of the user's own, once they open it, can be stretched or
	// narrowed by dragging its ends, as an e-reader's selection is. Each end
	// has a paper tab stuck to its line, the same in every theme, which
	// chooses only its material (DESIGN.md R113). The handles stand outside the body, in a shadow tree, so no CFI counts them
	// and no style of the book reaches them. They only serve a pointer: the
	// interface offers the same moves as buttons, a word at a time, for the
	// keyboard and screen readers.

	/**
	 * The highlight being adjusted, and the characters of its unit it covers
	 * while its user moves its ends. Until they move one, it is where its
	 * saved passage was found, and follows a change saved elsewhere.
	 * @typedef {{id: string, unit: string, start: number, end: number, found: boolean}} Adjusting
	 */

	/** @type {Adjusting | null} */
	let adjusting = null;
	/** @type {{edge: 'start' | 'end', pointer: number, dx: number, dy: number, x: number, y: number} | null} */
	let dragged = null;
	/** Pixels from the screen's edge where dragging a handle turns the page or scrolls. */
	const EDGE_ZONE = 32;
	const TURN_DELAY = 600;
	const SCROLL_STEP = 12;
	const TAB_WIDTH = 16;

	const handleHost = document.createElement('div');
	handleHost.setAttribute('aria-hidden', 'true');
	handleHost.style.cssText =
		'all: initial !important; position: fixed !important; inset: 0 !important; pointer-events: none !important; z-index: 2147483647 !important';
	const handleRoot = handleHost.attachShadow({ mode: 'closed' });
	const handleStyles = new CSSStyleSheet();
	handleStyles.replaceSync(`
		.handle { position: fixed; width: 2px; margin-left: -1px; display: none;
			--rim: color-mix(in srgb, var(--color), var(--edge) 55%); }
		.handle.shown { display: block; }
		.strip { position: absolute; inset-block: 0; left: 1px; width: 3px; background: var(--rim); }
		.leftward .strip { left: -2px; }
		.tab { position: absolute; left: 1px; width: 16px; height: 17px; box-sizing: border-box;
			background: var(--color); box-shadow: inset 0 0 0 1px var(--rim);
			filter: drop-shadow(0 1px 1px rgb(0 0 0 / 0.3)) drop-shadow(0 3px 3px rgb(0 0 0 / 0.18));
			transition: transform 0.12s ease-out; }
		.leftward .tab { left: auto; right: 1px; }
		.tab::after { content: ''; position: absolute; inset: 6px 4px; border: solid rgb(0 0 0 / 0.5); border-width: 1.5px 0; }
		.start .tab { top: -15px; border-radius: 4px 4px 1px 1px; transform-origin: bottom left; }
		.end .tab { bottom: -15px; border-radius: 1px 1px 4px 4px; transform-origin: top left; }
		.start.leftward .tab { transform-origin: bottom right; }
		.end.leftward .tab { transform-origin: top right; }
		.dragging .tab { transform: rotate(-7deg) scale(1.12);
			filter: drop-shadow(0 3px 2px rgb(0 0 0 / 0.3)) drop-shadow(0 9px 8px rgb(0 0 0 / 0.24)); }
		.grip { position: absolute; left: -9px; width: 36px; height: 36px;
			pointer-events: auto; touch-action: none; cursor: grab; }
		.leftward .grip { left: auto; right: -9px; }
		.start .grip { top: -36px; }
		.end .grip { bottom: -36px; }
		.dragging .grip { cursor: grabbing; }

		:host([data-material='paper']) .tab { background: linear-gradient(rgb(255 255 255 / 0.33), transparent 60%), var(--color); }
		:host([data-material='desk']) .tab { background: linear-gradient(90deg, rgb(255 255 255 / 0.4), transparent 35%, rgb(0 0 0 / 0.07)), var(--color); }
		:host([data-material='desk']) .strip { background: color-mix(in srgb, var(--color) 60%, rgb(255 255 255 / 0.7)); }
		:host([data-material='cabinet']) .handle { --rim: color-mix(in srgb, #a67c2e, var(--edge) 25%); }
		:host([data-material='cabinet']) .tab { background:
			repeating-linear-gradient(8deg, transparent 0 2px, rgb(90 50 20 / 0.06) 2px 3px),
			color-mix(in srgb, var(--color), #c9a873 28%); }
		:host([data-material='plain']) .tab { filter: none; }

		:host([data-still]) .tab { transition: none; transform: none; }

		@media (forced-colors: active) {
			.tab { border: 2px solid CanvasText; }
			.strip { background: CanvasText; }
		}
	`);
	handleRoot.adoptedStyleSheets = [handleStyles];
	const handles = {
		start: handleOf('start'),
		end: handleOf('end')
	};

	/** @param {'start' | 'end'} edge */
	function handleOf(edge) {
		const handle = document.createElement('div');
		handle.className = `handle ${edge}`;
		const strip = document.createElement('div');
		strip.className = 'strip';
		const tab = document.createElement('div');
		tab.className = 'tab';
		const grip = document.createElement('div');
		grip.className = 'grip';
		handle.append(strip, tab, grip);
		handleRoot.append(handle);
		grip.addEventListener('pointerdown', (event) => grab(event, edge, grip));
		grip.addEventListener('pointermove', drag);
		grip.addEventListener('pointerup', drop);
		grip.addEventListener('pointercancel', drop);
		return handle;
	}

	/**
	 * Starts adjusting a highlight of the user's own, or stops with null.
	 * Asking again for the one being adjusted finds its passage again where
	 * it is saved, as after a change the interface could not save.
	 * @param {string | null} id
	 */
	function adjust(id) {
		stopAdjusting();
		const annotation = id === null ? null : annotations.find((each) => each.id === id);
		if (!annotation || !annotation.own || annotation.bookmark) {
			paint();
			return;
		}
		ranges.delete(annotation.id);
		paint();
		const range = ranges.get(annotation.id);
		const flat = textOfUnit(annotation.unit);
		if (!range || !flat) {
			return;
		}
		const { start, end } = covered(flat, range);
		if (start < end) {
			adjusting = { id: annotation.id, unit: annotation.unit, start, end, found: true };
			const first = annotation.colors[0] ?? '';
			const color = COLOR.test(first) ? first : marker.own;
			for (const handle of Object.values(handles)) {
				handle.style.setProperty('--color', color);
				handle.style.setProperty('--edge', getComputedStyle(document.body).color);
			}
			if (!handleHost.isConnected) {
				document.documentElement.append(handleHost);
			}
			placeHandles();
		}
	}

	function stopAdjusting() {
		adjusting = null;
		dragged = null;
		clearTimeout(turnTimer);
		turnTimer = undefined;
		handleHost.remove();
	}

	/** Puts each handle at its end of the passage, when that end is on screen. */
	function placeHandles() {
		const flat = adjusting && textOfUnit(adjusting.unit);
		if (!adjusting || !flat || !hasPageOnScreen(adjusting.unit)) {
			handles.start.classList.remove('shown');
			handles.end.classList.remove('shown');
			return;
		}
		placeHandle(handles.start, flat, adjusting.start, 'start');
		placeHandle(handles.end, flat, adjusting.end - 1, 'end');
	}

	/**
	 * @param {HTMLElement} handle
	 * @param {FlatText} flat
	 * @param {number} index the passage's first character, or its last
	 * @param {'start' | 'end'} edge
	 */
	function placeHandle(handle, flat, index, edge) {
		const rect = rectsOnScreen(rangeOf(flat, index, index + 1))[0];
		if (!rect) {
			handle.classList.remove('shown');
			return;
		}
		const rtl = getComputedStyle(flat.nodes[index].parentElement ?? document.body).direction === 'rtl';
		const atLeft = (edge === 'start') !== rtl;
		const x = atLeft ? rect.left : rect.right;
		// The tab sticks out of the passage, unless the screen ends there.
		const leftward = atLeft ? x >= TAB_WIDTH : x > window.innerWidth - TAB_WIDTH;
		handle.classList.toggle('leftward', leftward);
		handle.style.left = `${x}px`;
		handle.style.top = `${rect.top}px`;
		handle.style.height = `${rect.height}px`;
		handle.classList.add('shown');
	}

	/**
	 * @param {PointerEvent} event
	 * @param {'start' | 'end'} edge
	 * @param {HTMLElement} grip
	 */
	function grab(event, edge, grip) {
		if (!adjusting) {
			return;
		}
		event.preventDefault();
		event.stopPropagation();
		grip.setPointerCapture(event.pointerId);
		const bar = handles[edge].getBoundingClientRect();
		// The pointer holds the tab, above the line or below it: what moves is
		// the point of the line it stands for, so the finger never hides it.
		dragged = {
			edge,
			pointer: event.pointerId,
			dx: bar.left - event.clientX,
			dy: bar.top + bar.height / 2 - event.clientY,
			x: event.clientX,
			y: event.clientY
		};
		handles[edge].classList.add('dragging');
		post({ type: 'adjusting', active: true });
	}

	/** @param {PointerEvent} event */
	function drag(event) {
		if (!dragged || event.pointerId !== dragged.pointer) {
			return;
		}
		dragged.x = event.clientX;
		dragged.y = event.clientY;
		moveDragged();
		nearEdge();
	}

	function moveDragged() {
		const flat = adjusting && textOfUnit(adjusting.unit);
		if (!adjusting || !flat || !dragged) {
			return;
		}
		const index = indexAt(flat, dragged.x + dragged.dx, dragged.y + dragged.dy);
		if (index === null) {
			return;
		}
		const { start, end } = adjusting;
		const moved =
			dragged.edge === 'start'
				? { start: Math.min(wordStart(flat.text, Math.min(index, end - 1)), end - 1), end }
				: { start, end: Math.max(wordEnd(flat.text, Math.max(index, start + 1)), start + 1) };
		if (moved.start !== adjusting.start || moved.end !== adjusting.end) {
			adjusting = { ...adjusting, ...moved, found: false };
			paint();
		}
	}

	/**
	 * The character of a unit's text at a point of the screen: the one after
	 * the caret there, so a point before the text is its first and a point
	 * past it is its end.
	 * @param {FlatText} flat
	 * @param {number} x
	 * @param {number} y
	 */
	function indexAt(flat, x, y) {
		// The handles follow the passage, and may stand where the pointer
		// points; hidden for that moment, they are never found there.
		handleHost.style.setProperty('visibility', 'hidden', 'important');
		const caret = caretAt(x, y);
		handleHost.style.setProperty('visibility', 'visible', 'important');
		if (!caret || !document.body.contains(caret.node)) {
			return null;
		}
		const point = document.createRange();
		point.setStart(caret.node, caret.offset);
		return firstIndex(flat.text.length, (i) => point.comparePoint(flat.nodes[i], flat.offsets[i]) >= 0);
	}

	/**
	 * @param {number} x
	 * @param {number} y
	 * @returns {{node: Node, offset: number} | null}
	 */
	function caretAt(x, y) {
		if ('caretPositionFromPoint' in document) {
			const position = document.caretPositionFromPoint(x, y);
			return position && { node: position.offsetNode, offset: position.offset };
		}
		const range = /** @type {Document & {caretRangeFromPoint?: (x: number, y: number) => Range | null}} */ (
			document
		).caretRangeFromPoint?.(x, y);
		return range ? { node: range.startContainer, offset: range.startOffset } : null;
	}

	/** @type {ReturnType<typeof setTimeout> | undefined} */
	let turnTimer;

	// Dragging an end to the screen's edge, and holding it there, turns the
	// page, or scrolls, so a passage can grow onto the next page, as on an
	// e-reader. It never leaves the unit: a highlight belongs to one.
	function nearEdge() {
		if (!dragged || fixed) {
			return;
		}
		if (flow === 'scrolled') {
			const direction = dragged.y < EDGE_ZONE ? -1 : dragged.y > window.innerHeight - EDGE_ZONE ? 1 : 0;
			if (direction !== 0 && turnTimer === undefined) {
				turnTimer = setTimeout(() => {
					turnTimer = undefined;
					scroller().scrollBy({ top: direction * SCROLL_STEP });
					moveDragged();
					nearEdge();
				}, 16);
			}
			return;
		}
		const direction = dragged.x > window.innerWidth - EDGE_ZONE ? 1 : dragged.x < EDGE_ZONE ? -1 : 0;
		const target = page + direction;
		if (direction === 0 || target < 0 || target >= pageCount()) {
			clearTimeout(turnTimer);
			turnTimer = undefined;
			return;
		}
		turnTimer ??= setTimeout(() => {
			turnTimer = undefined;
			if (dragged) {
				turnTo(target);
				moveDragged();
				nearEdge();
			}
		}, TURN_DELAY);
	}

	/** @param {PointerEvent} event */
	function drop(event) {
		if (!dragged || event.pointerId !== dragged.pointer) {
			return;
		}
		if (event.type === 'pointerup') {
			dragged.x = event.clientX;
			dragged.y = event.clientY;
			moveDragged();
		}
		handles[dragged.edge].classList.remove('dragging');
		dragged = null;
		clearTimeout(turnTimer);
		turnTimer = undefined;
		post({ type: 'adjusting', active: false });
		reportAdjusted();
	}

	/**
	 * Moves an end of the passage being adjusted by a word, earlier or later
	 * in the text, never past its other end.
	 * @param {'start' | 'end'} edge
	 * @param {'back' | 'forward'} direction
	 */
	function stepEdge(edge, direction) {
		const flat = adjusting && textOfUnit(adjusting.unit);
		if (!adjusting || !flat) {
			return;
		}
		const { start, end } = adjusting;
		const words = wordsOf(flat.text, edge === 'start' ? start : end);
		let moved = null;
		if (edge === 'start') {
			moved =
				direction === 'back'
					? words.findLast((word) => word.start < start)?.start
					: words.find((word) => word.start > start && word.start < end)?.start;
		} else {
			moved =
				direction === 'back'
					? words.findLast((word) => word.end < end && word.end > start)?.end
					: words.find((word) => word.end > end)?.end;
		}
		if (moved === undefined || moved === null) {
			return;
		}
		adjusting = { ...adjusting, ...(edge === 'start' ? { start: moved } : { end: moved }), found: false };
		paint();
		reportAdjusted();
	}

	/** Tells the interface the passage the highlight marks now, to save. */
	function reportAdjusted() {
		const flat = adjusting && textOfUnit(adjusting.unit);
		if (!adjusting || !flat) {
			return;
		}
		post({
			type: 'adjusted',
			id: adjusting.id,
			...passageOf(adjusting.unit, flat, adjusting.start, adjusting.end)
		});
	}

	// Ends move by whole words, as an e-reader's selection does, after the
	// rules of the book's language where the browser knows them.
	const segmenter =
		'Segmenter' in Intl ? new Intl.Segmenter(document.documentElement.lang || undefined, { granularity: 'word' }) : null;
	/** The words looked for around a place, on each side. */
	const WORD_WINDOW = 200;

	/**
	 * The start of the word a character is in; a space gives the word after
	 * it.
	 * @param {string} text
	 * @param {number} index
	 */
	function wordStart(text, index) {
		const at = text[index] === ' ' ? index + 1 : index;
		const word = wordsOf(text, at).find((word) => word.start <= at && at < word.end);
		return word?.start ?? at;
	}

	/**
	 * The end of the word the character before a place is in; a space gives
	 * the word before it.
	 * @param {string} text
	 * @param {number} index past the last character
	 */
	function wordEnd(text, index) {
		const at = text[index - 1] === ' ' ? index - 2 : index - 1;
		const word = wordsOf(text, at).find((word) => word.start <= at && at < word.end);
		return word?.end ?? at + 1;
	}

	/**
	 * The words of a text, as first and past-the-last indexes; around a place
	 * when one is given, since a unit may be long.
	 * @param {string} text
	 * @param {number} [around]
	 */
	function wordsOf(text, around) {
		const from = around === undefined ? 0 : Math.max(0, around - WORD_WINDOW);
		const to = around === undefined ? text.length : Math.min(text.length, around + WORD_WINDOW);
		const part = text.slice(from, to);
		if (!segmenter) {
			return [...part.matchAll(/\S+/g)].map((match) => ({
				start: from + (match.index ?? 0),
				end: from + (match.index ?? 0) + match[0].length
			}));
		}
		return [...segmenter.segment(part)]
			.filter((segment) => segment.isWordLike)
			.map((segment) => ({ start: from + segment.index, end: from + segment.index + segment.segment.length }));
	}


	post({ type: 'ready' });
})();
