# Keep a development checkout out of live Claude Code instances

A plugin installed from a `directory` marketplace is read in place: Claude Code executes
the checkout's plugin components on every hook, in every project that enables it. Editing
that checkout therefore changes the live plugin everywhere at once, independent of the git
branch. A `git` marketplace installs a copy under `~/.claude/plugins/cache/`, so a local
checkout has no effect until the plugin is updated.

Establish which one this checkout is before changing plugin components (the plugin root is
`plugins/we/`; `cli/` is its Go subproject):

- `claude plugin marketplace list` names each marketplace and its source, `Folder (<path>)`
  for a directory or a git URL.
- `claude plugin list` shows the path a plugin is read from.
- `~/.claude/settings.json` carries `extraKnownMarketplaces` and `enabledPlugins`; a
  directory source there is the live plugin root.

If a directory marketplace points at this checkout, do not change behavior on it. Repoint
the marketplace to the git remote and install from there, or do the work in a separate
`git worktree` outside the bound path and test it with `--plugin-dir <worktree>/plugins/we`.

A behavior change in a live plugin reaches every project that enables it at once, so the
checkout that serves other projects stays on the released commit. Removing a marketplace
uninstalls the plugins from it; repoint a source only when the user asked for that change,
and restore the install from the new source in the same pass.
