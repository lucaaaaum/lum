import type { ClientInit } from '@sveltejs/kit/hooks';
import { useChosenLanguage } from '#lib/language.js';

export const init: ClientInit = () => {
	useChosenLanguage();
};
