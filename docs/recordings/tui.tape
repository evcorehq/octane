# octane tui: filter the stories, run them, and read an OCPP message.
# See README.md.
Output docs/assets/tui.gif

Set Shell bash
Set FontFamily "JetBrains Mono"
Set Theme "Catppuccin Mocha"
Set Padding 16
Set Framerate 12
Set TypingSpeed 45ms

Set FontSize 16
Set Width 1280
Set Height 800

Env PS1 "$ "

Hide
Type "cd $OCTANE_DEMO_DIR && export OCTANE_CACHE_DIR=$(mktemp -d) && clear" Enter
Sleep 500ms
Show

Type "octane tui scenarios --connection my-csms" Enter
Sleep 3s
Type "/"
Sleep 500ms
Type "chargingprofile_clear_id"
Sleep 1s
Enter
Sleep 1s
Type "R"
Sleep 17s
Type "4"
Sleep 1s
Type "k"
Sleep 1s
Enter
Sleep 4s
Escape
Sleep 2s
Type "q"
Sleep 500ms
