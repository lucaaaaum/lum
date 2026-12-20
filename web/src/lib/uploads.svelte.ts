import { api, bodyOf } from '#lib/api/client.js';
import { describe } from '#lib/api/errors.js';
import { queryClient } from '#lib/api/queries.js';
import { m } from '#lib/paraglide/messages.js';

export type Upload = { key: number; file: File; downloadable?: boolean; error?: string };

/** Files waiting to be added to the user's documents, and those lum refused. */
export class Uploads {
	queue = $state<Upload[]>([]);
	failed = $state<Upload[]>([]);
	#sending = false;
	#nextKey = 0;
	#instance: () => string;

	constructor(instance: () => string) {
		this.#instance = instance;
	}

	/** Queues files, with whether they may be downloaded, or the user's default when undefined. */
	add(files: Iterable<File>, downloadable?: boolean) {
		for (const file of files) {
			this.queue.push({ key: this.#nextKey++, file, downloadable });
		}
		if (!this.#sending) {
			this.#send();
		}
	}

	// One file at a time, so a big batch neither floods lum nor competes for
	// the user's bandwidth.
	async #send() {
		this.#sending = true;
		while (this.queue.length > 0) {
			const upload = this.queue[0];
			try {
				await bodyOf(
					api.POST('/documents', {
						body: { file: '' },
						bodySerializer: () => {
							const form = new FormData();
							form.append('file', upload.file);
							if (upload.downloadable !== undefined) {
								form.append('downloadable', String(upload.downloadable));
							}
							return form;
						}
					})
				);
				queryClient.invalidateQueries({ queryKey: ['documents'] });
			} catch (error) {
				this.failed.push({
					...upload,
					error: describe(error, this.#instance(), {
						413: m.upload_too_large(),
						415: m.upload_unsupported()
					})
				});
			}
			this.queue.shift();
		}
		this.#sending = false;
	}

	dismiss(key: number) {
		this.failed = this.failed.filter((upload) => upload.key !== key);
	}
}
