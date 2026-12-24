const messages = {
	en: {
		opening: 'Opening your library…',
		failed: 'Your library could not be opened.',
		retry: 'Try again'
	},
	'pt-BR': {
		opening: 'Abrindo sua biblioteca…',
		failed: 'Não foi possível abrir sua biblioteca.',
		retry: 'Tentar de novo'
	}
};

// As the interface does (web/src/lib/language.ts): the first of the user's
// languages lum speaks, whatever the region, else English.
const locale =
	navigator.languages
		.map((tag) =>
			Object.keys(messages).find((known) => known.split('-')[0] === tag.toLowerCase().split('-')[0])
		)
		.find(Boolean) ?? 'en';

export const m = messages[locale];

export function translatePage() {
	document.documentElement.lang = locale;
	for (const element of document.querySelectorAll('[data-message]')) {
		element.textContent = m[element.dataset.message];
	}
}
