<!-- managed-by: cc-skills/project-todo -->
# TODO

- [x] [chore] Implement release distribution plan A1: add a tag-triggered release workflow that verifies tag/VERSION/plugin.json, cross-compiles platform binaries, builds the plugin with the bin/we launcher, and pushes it to the dist branch; point the marketplace entry at that branch ([.claude-plugin/marketplace.json](../.claude-plugin/marketplace.json))
- [x] [chore] Add make install (local trial install) and make dist (packaging shared with the release workflow), keep dev builds from overwriting the tracked launcher, and switch the README install section to standard marketplace commands ([Makefile](../Makefile))
