# 0010. Count hidden entries last

- **Status:** Ready
- **Created:** 2026-12-04

## Problem

Folder sizes ([spec 0008](../0008-folder-sizes/spec.md)) are counted one folder at a time, going all the way down into each subfolder before moving on to the next. Within a folder, subfolders are taken in name order, where a leading dot sorts first. So hidden folders such as `.git`, `.cache`, `.npm`, or `.local` are counted before anything visible next to them. They are often among the largest folders in the tree, and with hidden entries not shown (the default, [spec 0007](../0007-show-and-hide-hidden-entries/spec.md)) the user watches the progress indicator ([spec 0009](../0009-animated-progress-indicators/spec.md)) spin beside every folder they can see while Hedgecut works through folders they can't. In a home folder this can mean minutes before the first visible size appears.

Hidden entries still have to be counted: every folder's total includes them (spec 0008), and the root's total can't finish without them. What matters is the order, so that sizes the user can see arrive first.

## Principles

- **I (never block the user):** the first useful sizes should appear as soon as possible. Counting hidden folders last keeps them from holding up the visible ones, without making counting take any longer overall.
- **II (cheapest work first):** what is counted doesn't change, only the order. Counting still starts on its own and covers everything beneath the root.
- **III (standalone and portable):** "hidden" means the same as in spec 0007 on each platform: a dot name everywhere, and also the hidden attribute on Windows.
- **IV (explicit, previewed changes):** unaffected. Counting stays read-only.

## User stories

1. As a user, I want the sizes of the folders I can see to be counted before hidden ones next to them, so I get useful numbers sooner.
2. As a user, I want totals to stay exactly as they are, hidden contents included, so the faster answer is still the right one.

## Acceptance criteria

- [x] Given a folder with both hidden and non-hidden subfolders, then every non-hidden subfolder's size is finished before counting goes into any hidden subfolder of that folder. This applies in every folder, at any depth, including folders inside hidden ones.
- [ ] Given a hidden subfolder on Windows that's hidden by its attribute rather than its name, then it is counted after its non-hidden siblings, as with dot names.
- [x] Given non-hidden subfolders of the same folder, then they are counted in the same order relative to each other as before this change. The same holds among hidden subfolders.
- [x] Given a non-hidden folder that contains hidden entries, then its size still includes them and finishes only once they're counted, as in spec 0008. Counting hidden entries last doesn't mean leaving them out of a visible folder's total.
- [x] Given whether hidden entries are shown or not, at the start or toggled during counting, then the counting order is the same.
- [x] Given counting is stopped and resumed (spec 0008), then the resumed run follows the same order. Folders already finished are still not counted again.
- [x] Given any tree, then every folder's size, its `≥` and `—` markings, the root's total, and the footer's final item count are the same as before this change. A file with several hard links may now count toward a different folder, the first one reached in the new order, as spec 0008 already allows.
- [x] Given specs 0002 to 0009, then their criteria still hold.

## Out of scope

- Counting the folders on screen, or the ones the user expands or moves to, ahead of others. That's a broader kind of priority, worth its own spec if wanted.
- Skipping hidden entries, or counting them only when they're shown: totals must include them (spec 0008).
- Any other ordering among visible folders, such as by size or recency.

## Open questions

*None.*
