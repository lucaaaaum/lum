/** The width of a printed book, which a cover on the screen stands for. */
const widthInMillimeters = 140;
/** The cream paper most novels are printed on. */
const millimetersPerPage = 0.0635;
// A booklet still shows its pages, and a Bible still fits beside the others.
const thinnest = 8;
const thickest = 45;
/** What a book whose pages lum could not count is drawn as thick as: a novel. */
const usualPages = 250;

/** How thick a book is, as a fraction of its cover's width. */
export function thicknessOf(pages: number | undefined): number {
	const millimeters = (pages || usualPages) * millimetersPerPage;
	return Math.min(thickest, Math.max(thinnest, millimeters)) / widthInMillimeters;
}
