# octane adapter check against a control adapter. See README.md.
Output docs/assets/adapter-check.gif

Set Shell bash
Set FontFamily "JetBrains Mono"
Set Theme "Catppuccin Mocha"
Set Padding 16
Set Framerate 12
Set TypingSpeed 45ms

Set FontSize 14
Set Width 1400
Set Height 760

Env PS1 "$ "

Hide
Type "cd $OCTANE_DEMO_DIR && export OCTANE_CACHE_DIR=$(mktemp -d) && clear" Enter
Sleep 500ms
Show

Type "octane adapter check --connection my-csms" Enter
Sleep 7s
