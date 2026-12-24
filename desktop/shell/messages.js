const messages = {
	en: {
		title: 'Where are your books?',
		local: 'On this computer',
		localDescription: 'A library of your own, with no account and no server to set up.',
		servers: 'Your servers',
		connectTitle: 'Connect to a server',
		address: 'Address of the lum',
		connect: 'Connect',
		opening: 'Opening your library…',
		connecting: (library) => `Connecting to ${library}…`,
		remove: (library) => `Remove ${library} from the list`,
		failed: 'The library on this computer could not be opened.',
		invalid_address: 'This is not an address lum can open. Check it, such as livros.example.',
		unreachable: 'Nothing answered at this address. Check it, and whether the server is on.',
		not_lum: 'Something answered at this address, but it is not a lum.'
	},
	'pt-BR': {
		title: 'Onde estão seus livros?',
		local: 'Neste computador',
		localDescription: 'Uma biblioteca só sua, sem conta e sem servidor para montar.',
		servers: 'Seus servidores',
		connectTitle: 'Conectar a um servidor',
		address: 'Endereço do lum',
		connect: 'Conectar',
		opening: 'Abrindo sua biblioteca…',
		connecting: (library) => `Conectando a ${library}…`,
		remove: (library) => `Remover ${library} da lista`,
		failed: 'Não foi possível abrir a biblioteca deste computador.',
		invalid_address: 'O lum não consegue abrir este endereço. Confira se está como livros.example.',
		unreachable: 'Nada respondeu neste endereço. Confira se está certo e se o servidor está ligado.',
		not_lum: 'Algo respondeu neste endereço, mas não é um lum.'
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
