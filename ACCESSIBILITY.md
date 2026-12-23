# Accessibility

lum is built so that everyone can read with it, whatever the way they see, hear, move or use a computer.

## Target

The whole interface, the reader included, is to meet the [Web Content Accessibility Guidelines (WCAG) 2.2](https://www.w3.org/TR/WCAG22/) at level AA, also published as ISO/IEC 40500:2025, together with four criteria of level AAA: 2.1.3 Keyboard (No Exception), 2.3.3 Animation from Interactions, 2.4.13 Focus Appearance and 1.4.8 Visual Presentation. The same target meets EN 301 549 V4.1.1 in the European Union and ABNT NBR 17225 in Brazil. The books themselves are their publishers': lum never takes away what a book does for accessibility, and tells its readers what that is.

## How it is checked

Every pull request runs the interface in a browser and checks every screen, the reader in each of its palettes and with reduced motion, against the WCAG 2.2 A and AA rules of [axe-core](https://github.com/dequelabs/axe-core). It also checks that each screen has its landmarks, one heading and a matching title, a link to skip to its content, focus moved to the heading of each new screen, a visible outline contrasting 3:1 on every control the keyboard reaches, form fields whose boundaries contrast 3:1, errors tied to their fields, controls of 44 by 44 CSS pixels on touch screens, and no sideways scrolling at 320 CSS pixels wide (400% zoom). The interface's type check fails on any accessibility warning of the Svelte compiler. A pull request that breaks any of these cannot be merged.

Automated checks find only part of the problems, so the main flows are also tried by hand with screen readers before each release.

## What does not meet the target yet

lum is a work in progress, and these parts are known not to meet the target yet. Each is planned, in this order, in the [roadmap](ROADMAP.md#accessibility):

- Keyboard: some composite controls (the documents grid, the shelves, the rating stars) do not yet move with the arrow keys, and there are no keyboard shortcuts;
- Motion: animations follow the system's reduced motion setting only where the browser applies it, with no setting of lum's own;
- Screen readers in the reader: page turns, highlights and margin notes are not announced yet, and moving through a book with a screen reader does not yet turn its pages;
- The books' own accessibility: lum does not yet read or show a book's accessibility metadata.

## Reporting a problem

If something in lum is hard or impossible to use with the way you read, please [open an accessibility issue](https://github.com/lucaaaaum/lum/issues/new?template=accessibility.yml). Say what you were trying to do, what happened, and, if you can, which browser and which assistive technology you use. No technical knowledge is needed, and a report in Portuguese is as welcome as one in English.
