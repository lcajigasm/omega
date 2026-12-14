# Trash

[omega](../../README.md) › [Manual](README.md) › Trash

Run `omega trash` to list the home Trash, including hidden items. The preview
shows the volume path, item names, logical sizes in bytes and ages. Hard links
can make the total larger than the space recovered. Linux uses the local
DeletionDate from the matching trashinfo file when available. Otherwise the
age is labelled **modified** and may predate the move to Trash.

Run `omega trash --empty` in a terminal to see a fresh preview and type
`EMPTY` to permanently remove those items. This cannot be undone. Use
`--dry-run` to preview without prompting. Scheduled runs and piped answers
cannot approve deletion. The command does not accept `--yes`.

- macOS covers `~/.Trash` and leaves the top-level Finder file `.DS_Store`.
- Linux covers `$XDG_DATA_HOME/Trash` with an absolute data path, otherwise
  `~/.local/share/Trash`. Both files and info directories must exist for
  an existing Trash. Each payload needs its own regular .trashinfo file.
  Orphan metadata stays in place. Linux must support statx mount IDs.
- External volume trash folders and the Windows Recycle Bin are outside
  this command. Use the operating system to inspect them.

Links are unlinked as entries. A nested mount or a change detected during
the second scan stops the operation. Omega rechecks each entry before
removing it and deletes metadata after its payload. The operation is not
atomic. A concurrent change or permission error can stop a partially
completed run. Preview again before retrying.
