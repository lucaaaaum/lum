# Design

These rules say how lum should look, move and behave, for every screen and every theme. Read them before changing the interface, and cite in the pull request the rules a change applies (`R22`, `R80`…).

- The numbers are stable. A rule that changes keeps its number; a rule that is dropped stays as _Withdrawn_, so older pull requests still point to the right rule.
- The rules hold no values. Sizes, durations, colors and scales belong to each theme, which chooses them within the rules.
- Where a rule describes something lum does not do yet, [ROADMAP.md](ROADMAP.md) lists it with the rule's number.
- The accessibility target and the concrete rules each component is built against are in the Accessibility section of [ARCHITECTURE.md](ARCHITECTURE.md). The rules here never lower them.

## Principles

- **R1.** "We don't want people to use lum - we want people to read books." Every screen serves reading and gets out of its way.
- **R2.** lum is fun outside the reading page: the lively theme is there to invite exploring.
- **R3.** Design from the reader and what they want to do (user-centered design), not only to look friendly.
- **R4.** Follow, as a base, the principles of Apple's 1987 Human Interface Guidelines (metaphors, direct manipulation, see and point, consistency, WYSIWYG, user control, feedback, forgiveness, perceived stability, aesthetic integrity) and of Apple's current ones (purpose, agency, responsibility, familiarity, flexibility, simplicity, craft, delight).
- **R5.** Every effect communicates something; delight is never mere decoration.
- **R6.** Simple things are simple, and complex things are possible.
- **R7.** Show more and ask for fewer clicks: the library and the reader are information software.
- **R8.** Follow the patterns people already know from other readers.
- **R9.** Judge usability without being swayed by beauty, which makes people more forgiving of flaws.

## Customization and profiles

- **R10.** Almost everything is adjustable, and every default is good for someone who never changes anything.
- **R11.** The administrator can turn any option off, and an option turned off disappears from the interface.
- **R12.** Settings come in two levels: theme, typeface and size up front, with ready-made suggestions, and everything else in an advanced mode with nothing hidden.
- **R13.** Every setting shows a live preview, also while its control is being dragged, and is settled in seconds.
- **R14.** Profiles and themes can be exported, imported and shared.
- **R15.** Offer a reading speed test per typeface, because the preferred typeface is not always the fastest.
- **R16.** lum never undoes a user's choice on its own, not even when a theme is updated.
- **R17.** Prefer settings the user controls to interfaces that rearrange themselves.
- **R18.** When a new book is opened, lum suggests the most fitting reader profile, which the reader accepts or changes; the suggestion is on by default and can be turned off.
- **R19.** lum remembers where it was: it opens on the last book at the last page, and keeps the size and position of panels.

## Themes and metaphors

- **R20.** Light and dark follow the system by default, and the user can fix either one; no theme changes with the time of day.
- **R21.** The look may change, the layout may not: theme and layout are separate layers. A control stands in the same place, at the same size, in every theme, whatever its typeface.
- **R22.** The reading page is calm: fun, ornaments and festive themes live on the shelves, the library, the menus and the transitions, never over the text.
- **R23.** Seasonal festive themes (Christmas, Halloween and others) appear on their own in their season and can be turned off in the settings.
- **R24.** Strong skeuomorphism, such as a wooden bookcase, is an optional theme, never the default.
- **R25.** The 3D book is independent of the theme and has its own implementation; in it, the content is a texture on the 3D page.
- **R26.** E-ink is not a mode of its own: it is a black and white theme combined with hard shadows, reduced motion and paged menus.
- **R27.** Metaphors are concrete and obvious, and followed faithfully; a shelf, a book or a scroll never becomes a riddle.
- **R28.** A physical object appears only where it explains the function (shelf, folder, trash), never as an ornament.
- **R29.** Shapes come from real reading objects: spine, bookmark, library card, sticky note.
- **R30.** Use a reader's words (shelf, bookmark, note), never the system's internal terms.
- **R109.** No text is written straight on a theme's background: it sits on something the theme's world would write on, such as a sheet, a card or a paper label.
- **R31.** When a theme changes much in a release, offer a way back to the previous one for a while.

## Depth and shadow

- **R32.** Every shadow and bevel comes from a single light source above, so shadows fall further down than sideways.
- **R33.** There is one scale of elevation: the higher an element, the larger, softer and more layered its shadow.
- **R34.** Physical rules are consistent: an element never passes through another, children sit at their parent's elevation, and siblings scroll together, like books on a shelf.
- **R35.** A shadow takes the color of the background, darker and less saturated, never pure black.
- **R36.** Cut or pointed shapes, such as sticky notes and speech bubbles, cast a shadow that follows their outline.
- **R37.** Effect materials, such as glass or paper, belong only to the navigation layer, never over content and never stacked on each other.
- **R38.** Chrome and controls are neutral; color belongs to the covers and, as an accent, only to the main action.
- **R39.** Panels without focus lose the color of their controls.
- **R40.** Buttons sink when pressed, instead of sliding sideways.
- **R41.** What is clickable looks clickable, with enough contrast.
- **R42.** Covers have a spine drawn on their left edge and a shadow that lifts them off the screen.
- **R43.** Texture and shadow never make lum slow: the rich form costs about the same as the plain one.

## Objects

- **R113.** One object for each action, the same in every theme: what it is, where it stands, how it opens, how it is taken and its states never change with the theme, which chooses only its material, color, texture and wear.
- **R114.** An object keeps the gesture of the real one (pulling a ribbon, peeling a sticky note) and drops its limits: the box opens without a latch, the ribbon never runs out, the eraser leaves no smudge.
- **R115.** Every object is a real control underneath: buttons, radio groups and lists with a name, a state and visible focus; a screen reader hears "Highlighter, group Characters, selected", never "red pencil".
- **R116.** Every object has a shortcut and a direct way: nobody has to open a box to change tools, and the object shows the result.
- **R117.** What is on shows by place and shape, never by color alone: the chosen tool rises out of its box, the current bookmark hangs longer, the chosen group has its name written (R88).
- **R118.** Pressed sinks, chosen stands out: pressing follows R40, while the piece chosen leaves its place, as a pencil taken from its tin, and goes back when another is chosen.
- **R119.** Objects follow the one light from above (R32): what hangs (ribbon, string) casts its shadow down, what lies flat (a pencil) a short wide one, what stands up (an open lid) a long one.
- **R120.** No object lies over the text being read (R22, R56): boxes and trays stay in the margin or the bar, and only the marks the reader made (highlight, note, margin line) go on the page.
- **R121.** With reduced motion an object changes state without moving: the lid shows open, the pencil shows out (R58); frequent actions have no animation by default (R53).
- **R122.** Wear tells of use, never decorates: where a theme has wear, it shows where the hand goes most, and never changes once the user turns it off (R16).
- **R123.** In the plain theme each object is its minimal form, flat and without material: the box a panel, the pencil a button with an icon; its place and behavior stay the same.
- **R124.** An object costs what its plain form costs (R43): textures come from gradients and light filters made once, never from large images or heavy filters redrawn every frame.

## Motion

- **R44.** Describe animations as springs, by damping and response rather than duration, with no bounce by default.
- **R45.** Bounce only when the gesture carries momentum, such as dragging to dismiss.
- **R46.** Every animation can be interrupted and redirected midway.
- **R47.** An object follows the finger or the pointer one to one, and a drag starts only after a small movement.
- **R48.** A gesture's destination comes from its momentum, not only its position: a book can be flung onto a shelf.
- **R49.** Edges stretch elastically, to show that the end was reached and not that lum froze.
- **R50.** A book opens from its cover on the shelf and returns to the same place when closed.
- **R51.** Elements materialize instead of just appearing: the book opens, the scroll unrolls.
- **R52.** Motion varies with an object's weight, without making the interface slow.
- **R53.** Frequent actions, such as turning a page from the keyboard or highlighting, have no animation by default; the theme and the user may turn one on.
- **R54.** Eye-catching animation only for what needs attention now; everything else, sparingly.
- **R55.** When an element is lifted, animate only position, scale and opacity, never the layered shadows.
- **R56.** Nothing moves inside the text while it is being read.
- **R57.** Motion is never the only way to tell something.
- **R58.** With reduced motion turned on, in the system or in lum, animations become fades and ornaments stand still.

## Typography and the reader

- **R59.** Text size, line height, line length, paragraph spacing, indent, and word and letter spacing each have a default comfortable for long reading and a bounded range of adjustment.
- **R60.** There is a long-line option for fast reading.
- **R61.** One paragraph style at a time: a first-line indent or space between paragraphs, never both.
- **R62.** Few typefaces, well chosen and with good diacritics, Atkinson Hyperlegible and a dyslexia typeface among them, and an option to apply one typeface to every book.
- **R63.** The default typeface is a sturdy serif, with serifs that hold up at small sizes.
- **R64.** Justify only with hyphenation, kerning and ligatures on; where there is no hyphenation, align left; never justify headings or tables.
- **R65.** Never pure black on white: dark gray text, or a slightly gray background.
- **R66.** Never all caps in long passages.
- **R67.** Paged mode is the default, and scrolling is an option.
- **R68.** In night palettes each book can dim or invert its images, and there is a pure black palette for OLED screens.
- **R69.** Drop caps and well-placed images make the page look like a book's.
- **R70.** The footer shows, as the reader chooses, time left, chapter, position and the print edition's page, with a "go to" by percentage.
- **R71.** No dialog interrupts reading, and no time goal pressures the reader.
- **R72.** The non-fiction mode gets extra care, because informative texts lose more comprehension on screen.
- **R73.** Touching a word offers a dictionary, Wikipedia, AI and a translator.
- **R74.** Reading aloud highlights the word or sentence being read.
- **R75.** Evaluate foliate-js as the base of the renderer.
- **R108.** To read, the book is taken off the shelf and laid on a bench: the page is an object with room around it, on a surface other than the shelves', and the bench, not the page, carries the theme.

## Interaction and feedback

- **R76.** Avoid modes; where one exists, such as selecting or annotating, it is always visible, for example in the pointer.
- **R77.** Choose the object first, then the action.
- **R78.** Temporary behaviors are tied to a held key, such as showing the line ruler only while its key is pressed.
- **R79.** Every action feels immediate; what takes time (an import, a sync, the reading position) shows its state, with an exact bar when the total is known and an indeterminate one when it is not, saying what is happening and why.
- **R80.** Everything that deletes has an undo or a trash, and irreversible losses are warned about beforehand.
- **R81.** Error messages use plain language and say what went wrong and how to fix it.
- **R82.** The main action has few options, the recommended one stressed and the rest revealed gradually.
- **R83.** Targets are large and close to the focus: in the reader, a click anywhere on either half of the screen turns the page.
- **R84.** A button lights up on touch and acts only on release, with an extra margin around it; dragging off it cancels, and gestures that delete act only on release.
- **R85.** The space between clickable elements fits the focus ring, and groups are set further apart than the items of one group.
- **R86.** An unavailable action is dimmed, not hidden, unless the administrator turned it off.
- **R110.** A setting's control touches the text that names it, above it or beside it, on every width of screen; room to spare holds more settings side by side, never a gap between a text and its control.
- **R111.** A choice among a few options that need explaining is a menu whose list explains each one; closed, it says only which one is chosen. What is chosen by how it looks (a theme, a typeface, a color) opens a dialog that shows each option as it looks. A setting carries a text only when its name leaves out something the user must know, such as a limit or who will see it. The way to save a long form follows the user down the screen.
- **R130.** A form over the book is as small as what it is for: the field to write in first, then one row of actions, with what is rarely changed behind a button of that row. No field has a text explaining it.
- **R112.** On a phone the main screens are always in sight, in a bar at the foot of the screen, each with its icon and its name, never behind a menu button; the top holds only the library's name and what is needed everywhere.

## Accessibility

- **R87.** The layout stays whole under the text spacing of WCAG 2.2 success criterion 1.4.12, with widths measured in `em`.
- **R88.** Color is never the only signal of anything, and light blue is never used for text or thin lines.
- **R89.** lum detects a screen reader and turns its support on by itself, and everything can be reached by keyboard.
- **R90.** Respect the system's preferences for more contrast and less transparency.
- **R91.** lum has its own shortcut map, fully remappable, with calibre's as an alternative.
- **R92.** The book's record shows the accessibility summary the EPUB carries.

## Library

- **R93.** The home screen is "Reading now", with the books in progress always in view and a "Want to read" list that receives the books just added.
- **R94.** Finishing a book is a moment crafted with care, and the book goes to the automatic "Finished" collection, with a timeline and an editable finish date.
- **R95.** A shelf is a grid with a stable place for each book.
- **R96.** Dynamic shelves are defined by rules and can be pinned to the home screen.
- **R97.** Files come in through an inbox folder, receive metadata and go through a review queue; the administrator can let them straight in.
- **R98.** Metadata comes from Google Books, Open Library and Amazon, and is always editable.
- **R99.** Integrations on the level of Kavita: OPDS, progress synced with KOReader, send to Kindle, sign-in through OIDC and access restricted per library.
- **R100.** Highlights and notes are synced, gathered on one screen for the whole library and exportable to Obsidian.
- **R101.** Search combines full text and metadata filters, and search inside a book ignores accents.
- **R102.** Other books by the same author or in the same series show without leaving the list.
- **R103.** In the tag browser, each click switches a tag between including and excluding, and dropping a book on a tag applies it.
- **R104.** A search result is a comparison page, with synopsis, rating and series.
- **R105.** A book's record shows only the fields that apply to it, and the advanced ones appear on demand.
- **R106.** lum stays a light Go binary, with no external database.
- **R107.** Each row of books stands on one shelf that runs the whole width of the case, from wall to wall, however few books the row holds.
- **R125.** Books and the shelf they stand on are seen from one place: the angle is the user's choice, the same in every theme, never from below, and the shelf shows its top exactly when the books are seen from above it. A turned book shows its pages, as thick as the real book up to a limit.
- **R126.** A book answers the reader by opening: a little when it is pointed at or focused, and all the way when it is read, its blank pages growing into the reader's, in the color of the reader's paper, until the text is drawn on them. Left, it shuts the same way backwards, into its cover and its place, however the reader was left. It never delays what it opens: any key or click ends it, and reduced motion skips it.
- **R127.** On a shelf, a book's cover opens its text and its name opens its own screen, with its description and settings. A book lum cannot show opens its own screen from both. On its own screen the cover opens the text too, and stays shut when lum cannot show it.
- **R128.** Every screen stays whole when the system enlarges its text, as many phones do: what stands side by side goes one under the other, a button's words break in lines, and only the names of the bar at the foot of a phone keep their size, so all of them stay in sight (R112).
- **R129.** In the reader a finger turns the page by touching its sides, and touching the middle hides the bars and brings them back, as in other readers (R8); on a phone that takes the place of the button that hides them.

## Open questions

Not decided yet; do not build on them until they move into the rules above.

- Whether to add to the principles three of the 1992 guidelines: no modes, knowing the audience, and accessibility.
- Whether books, collections and notes share the same actions (move, copy, delete, properties, undo).
- Whether the flat design gets a page-turn animation, as an option, and whether it starts from StPageFlip.
- Whether the calendar of festive themes follows the region or the user's choice.
