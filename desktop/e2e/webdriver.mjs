import { execFile, spawn } from 'node:child_process';
import { once } from 'node:events';
import { setTimeout as sleep } from 'node:timers/promises';
import { promisify } from 'node:util';

const elementKey = 'element-6066-11e4-a52e-4f735466cecf';

/** Tries again until `attempt` gives a truthy value, and returns it. */
export async function until(what, attempt, timeout = 15_000) {
	const end = Date.now() + timeout;
	let last;
	while (Date.now() < end) {
		try {
			const value = await attempt();
			if (value) {
				return value;
			}
		} catch (error) {
			last = error;
		}
		await sleep(100);
	}
	throw new Error(`Timed out waiting for ${what}`, { cause: last });
}

/**
 * A session bus of its own, since the app finds the one already open through
 * it, and that could be the user's.
 */
async function startBus() {
	const config = process.env.DBUS_SESSION_CONFIG;
	const bus = spawn(
		'dbus-daemon',
		[config ? `--config-file=${config}` : '--session', '--nofork', '--print-address'],
		{ stdio: ['ignore', 'pipe', 'ignore'] }
	);
	const [address] = await Promise.race([
		once(bus.stdout, 'data'),
		once(bus, 'exit').then(([code]) => {
			throw new Error(`dbus-daemon ended with ${code}`);
		})
	]);
	// It may listen at several addresses, of which the app takes one.
	return { address: String(address).trim().split(';')[0], stop: () => bus.kill() };
}

/**
 * Opens the app through WebKitWebDriver (W3C WebDriver), with an environment
 * of its own. Closing it ends the app.
 */
export async function openApp(binary, { args = [], env = {}, port }) {
	const bus = await startBus();
	const surroundings = { ...process.env, ...env, DBUS_SESSION_BUS_ADDRESS: bus.address };
	const driver = spawn('WebKitWebDriver', [`--port=${port}`], {
		env: { ...surroundings, TAURI_AUTOMATION: 'true', TAURI_WEBVIEW_AUTOMATION: 'true' },
		stdio: ['ignore', 'inherit', 'inherit']
	});
	const base = `http://127.0.0.1:${port}`;

	async function send(method, path, body) {
		const response = await fetch(base + path, {
			method,
			body: body === undefined ? undefined : JSON.stringify(body),
			signal: AbortSignal.timeout(30_000)
		});
		const { value } = await response.json();
		if (!response.ok) {
			throw new Error(`${path}: ${value.error}: ${value.message}`);
		}
		return value;
	}

	const stop = () => {
		driver.kill();
		bus.stop();
	};
	const { sessionId } = await start(send, binary, args).catch((error) => {
		stop();
		throw error;
	});
	const session = (method, path, body) => send(method, `/session/${sessionId}${path}`, body);

	let wheel = 0;
	const app = {
		resize: (width, height) =>
			promisify(execFile)('xdotool', ['getactivewindow', 'windowsize', width, height].map(String)),
		/** Presses keys as the keyboard does, reaching the menu bar, which the driver cannot. */
		pressKeys: (keys) => promisify(execFile)('xdotool', ['key', keys]),
		/** The title of the window that takes the keyboard, which may be a system dialog. */
		activeTitle: async () => {
			const { stdout } = await promisify(execFile)('xdotool', ['getactivewindow', 'getwindowname']);
			return stdout.trim();
		},
		/** Starts the app once more, as its icon does, and waits for that one to end. */
		startAgain: async (...args) => {
			const second = spawn(binary, args, { env: surroundings, stdio: 'inherit' });
			const [code] = await once(second, 'exit');
			return code;
		},
		run: (script, ...args) => session('POST', '/execute/sync', { script, args }),
		url: () => session('GET', '/url'),
		refresh: () => session('POST', '/refresh', {}),
		go: (url) => session('POST', '/url', { url }),
		windows: () => session('GET', '/window/handles'),
		switchTo: (handle) => session('POST', '/window', { handle }),
		find: (selector) =>
			until(selector, () =>
				session('POST', '/element', { using: 'css selector', value: selector })
			).then((found) => found[elementKey]),
		/** The control whose visible text or accessible name is `name`. */
		named: (name) =>
			until(`"${name}"`, () =>
				session('POST', '/element', {
					using: 'xpath',
					value: `//*[self::button or self::a or self::label or self::summary][normalize-space(.)="${name}" or @aria-label="${name}"]`
				})
			).then((found) => found[elementKey]),
		click: (element) => session('POST', `/element/${element}/click`, {}),
		type: (element, text) => session('POST', `/element/${element}/value`, { text }),
		text: (element) => session('GET', `/element/${element}/text`),
		press: (key) =>
			session('POST', '/actions', {
				actions: [
					{
						type: 'key',
						id: 'keyboard',
						actions: [
							{ type: 'keyDown', value: key },
							{ type: 'keyUp', value: key }
						]
					}
				]
			}),
		/**
		 * Turns the wheel over a point of the window, down with a positive
		 * `delta`. The driver sends how much each value differs from the last
		 * one, so they add up.
		 */
		turnWheel: (x, y, delta) => {
			wheel += delta;
			return session('POST', '/actions', {
				actions: [
					{
						type: 'wheel',
						id: 'wheel',
						actions: [{ type: 'scroll', x, y, deltaX: 0, deltaY: wheel, duration: 0 }]
					}
				]
			});
		},
		enter: (frame) => session('POST', '/frame', { id: { [elementKey]: frame } }),
		/**
		 * Leaves any frame. Switching to the window works even when the page
		 * has replaced the frame, which strands the driver otherwise.
		 */
		leaveFrame: async () => {
			const [handle] = await session('GET', '/window/handles');
			await session('POST', '/window', { handle });
		},
		screenshot: () => session('GET', '/screenshot'),
		close: async () => {
			// The driver sometimes never answers once the app is gone.
			await Promise.race([session('DELETE', '').catch(() => {}), sleep(10_000)]);
			stop();
		}
	};
	return app;
}

async function start(send, binary, args) {
	await until('the driver', () => send('GET', '/status'));
	return send('POST', '/session', {
		capabilities: { alwaysMatch: { 'webkitgtk:browserOptions': { binary, args } } }
	});
}
