import { paraglideVitePlugin } from '@inlang/paraglide-js';
import tailwindcss from '@tailwindcss/vite';
import adapter from '@sveltejs/adapter-static';
import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig } from 'vite';

// The lum the development server sends API requests to, so the interface
// runs on the same origin as the API, as it does once built into lum.
const api = process.env.LUM_DEV_API ?? 'http://localhost:8080';

export default defineConfig({
	plugins: [
		tailwindcss(),
		sveltekit({
			compilerOptions: {
				// Force runes mode for the project, except for libraries. Can be removed in svelte 6.
				runes: ({ filename }) =>
					filename.split(/[/\\]/).includes('node_modules') ? undefined : true
			},
			// A single-page application: lum serves index.html for every path
			// that names no file, and the browser routes it.
			adapter: adapter({
				pages: 'build/site',
				assets: 'build/site',
				fallback: 'index.html'
			})
		}),

		paraglideVitePlugin({
			project: './project.inlang',
			outdir: './src/lib/paraglide',
			strategy: ['custom-choice', 'baseLocale'],
			emitTsDeclarations: true
		})
	],
	environments: {
		client: {
			build: {
				rolldownOptions: {
					output: {
						// What most screens share comes in one file: split by who uses it, the
						// first screen asked for some eighty, and a phone waits for each round.
						codeSplitting: {
							groups: [{ name: 'shared', test: /\.(js|ts|svelte)$/, minShareCount: 4 }]
						}
					}
				}
			}
		}
	},
	server: {
		proxy: { '/api': api }
	}
});
