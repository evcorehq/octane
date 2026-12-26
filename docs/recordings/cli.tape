# octane run against a CSMS and its control adapter. See README.md.
Output docs/assets/cli.gif

Set Shell bash
Set FontFamily "JetBrains Mono"
Set Theme "Catppuccin Mocha"
Set Padding 16
Set Framerate 12
Set TypingSpeed 45ms

Set FontSize 18
Set Width 1200
Set Height 460

Env PS1 "$ "

Hide
Type "cd $OCTANE_DEMO_DIR && export OCTANE_CACHE_DIR=$(mktemp -d) && clear" Enter
Sleep 500ms
Show

Type "octane list scenarios --tag authorize" Enter
Sleep 3s
Type "octane run scenarios --tag authorize --connection my-csms --progress text" Enter
Sleep 13s
Type "echo $?" Enter
Sleep 4s
