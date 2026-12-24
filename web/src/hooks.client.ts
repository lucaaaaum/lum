import type { ClientInit } from '@sveltejs/kit/hooks';
import { useChosenLanguage } from '#lib/language.js';
import { enterLocally } from '#lib/local.js';

export const init: ClientInit = async () => {
	useChosenLanguage();
	await enterLocally();
};
