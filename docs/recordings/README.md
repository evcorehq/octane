# Recordings

The scripts of the recordings in [docs/assets](../assets). Each `.tape` file is a
script for [VHS](https://github.com/charmbracelet/vhs), which types the commands in a
real terminal and writes a GIF or a video.

| Script | Shows |
| --- | --- |
| [tui.tape](./tui.tape) | `octane tui`: filter the stories, run them, open a message |
| [cli.tape](./cli.tape) | `octane list` and `octane run` |
| [set-the-urls.tape](./set-the-urls.tape) | `octane tui` with the addresses as flags and in a connection profile. It writes the video of the website |
| [adapter-check.tape](./adapter-check.tape) | `octane adapter check` |

The recordings show real runs, so a CSMS and its control adapter must run first.

1. Install `vhs`, `ttyd`, `ffmpeg`, `gifsicle` and the font JetBrains Mono.
2. Start a CSMS and its control adapter.
3. Make a directory with a copy of `scenarios`, a copy of `octane.yml` in which
   `ocppVersion` is empty, and the connection profile `connections/my-csms.yaml` with
   the two addresses. `set-the-urls.tape` writes this profile again with
   `ws://localhost:9000` and `http://localhost:8100`, so use these addresses.
4. Record from the root of this repository:

   ```bash
   make recordings OCTANE_DEMO_DIR=/path/to/that/directory
   ```

Record again when the output of a command or the screen of `octane tui` changes. Look
at the new files before you commit them: a pause in a script can be too short for a
slower CSMS.
