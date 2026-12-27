# octane tui: set the address of the CSMS, with flags and with a connection profile.
# See README.md.
Output website/static/video/set-the-urls.mp4
Set Shell bash
Set FontFamily "JetBrains Mono"
Set Theme "Catppuccin Mocha"
Set Padding 20
Set Framerate 20
Set TypingSpeed 40ms
Set FontSize 20
Set Width 1600
Set Height 900
Env PS1 "$ "

Hide
Type "cd $OCTANE_DEMO_DIR && export OCTANE_CACHE_DIR=$(mktemp -d) && clear" Enter
Sleep 500ms
Show

Type "# Without an address, the TUI opens but cannot run a story" Enter
Sleep 800ms
Type "octane tui scenarios/v16" Enter
Sleep 4s
Type "r"
Sleep 4s
Type "q"
Sleep 1s

Type "clear" Enter
Type "# Way 1: give the two addresses as flags" Enter
Sleep 800ms
Type "octane tui scenarios/v16 \" Enter
Type "  --csms-endpoint ws://localhost:9000 \" Enter
Type "  --control-endpoint http://localhost:8100"
Sleep 2500ms
Enter
Sleep 3500ms
Type "r"
Sleep 6s
Type "q"
Sleep 1s

Type "clear" Enter
Type "# Way 2: save them once in a connection profile" Enter
Sleep 800ms
Type "mkdir -p connections" Enter
Type "cat > connections/my-csms.yaml <<EOF" Enter
Type "csmsEndpoint: ws://localhost:9000" Enter
Type "controlEndpoint: http://localhost:8100" Enter
Type "EOF" Enter
Sleep 2s
Type "octane tui scenarios/v16 --connection my-csms"
Sleep 1500ms
Enter
Sleep 4s
Type "j"
Sleep 800ms
Type "r"
Sleep 6s
Type "q"
Sleep 1500ms
