# Windows test checklist

Record Windows version, CPU architecture, touchpad model and driver version with results. These are proposed hardware checks. A successful cross-build does not establish hardware support.

1. Launch the extracted executable as a standard user. Check that the Studio tab opens, that the app can be resized, and that a second launch reports an existing instance.
2. Enable **Test only**. Keep the Studio visible. With the Everyday profile selected, hold Left Alt before touching the pad. Test each edge, the three tap zones, both circles and all four center swipes. Check the action labels against the README. The pointer should stay fixed and no assigned action should reach other apps. Release Left Alt and confirm movement resumes immediately.
3. Add a second finger during a stroke. Check that the stroke is cancelled. Release and retry with one finger. Driver reporting varies, especially on devices with hybrid reports.
4. Try Screen edges with a mouse on each monitor. Start near the right edge, hold Left Alt and move up. Test a center swipe and a stationary top button press. Release the key to finish.
5. Change one binding, restart the app, and verify persistence. Reset that profile. Check that the other three profiles are unchanged.
6. Disable Test only. Start at low volume and try a short volume gesture. Test brightness on a supported laptop. Keep a video player focused for the arrow-key seek test. Use a disposable document to check custom shortcuts.
7. Minimize the window and repeat a gesture. Check the indicator. Pause in the header and confirm that Windows gets the activation key again. Close the app and confirm the hotkey is released.

## Cursor, Alt and tray regression checks

- In live mode, make a short upward drag on the right side of the Studio pad and confirm Windows increases volume. Repeat in Test only and Paused modes and confirm that the volume stays unchanged.
- Repeat the screen test with cursor lock enabled and disabled. Use a secondary display to the left of the primary. Verify the locked pointer never jumps to the virtual endpoint.
- Try Alt+Tab and Alt+F4 without touching the pad. Check that Right Alt or AltGr still works. In a text editor confirm a gesture bound to an arrow sends a plain arrow, then verify Alt is released. Repeat after cancelling a hold with another key.
- Close with X. Check that the tray icon remains, that Left Alt gestures work in another app and that restarting the executable brings back one existing window. Check pause, resume, reopen and Quit from the tray. Verify that Quit removes the icon and returns normal pointer and Alt behavior.
- Restart Explorer while the window is hidden and check that the tray icon returns. If the icon cannot be created, the app should remain accessible or exit on close.
- Upgrade an alpha 1 configuration with F8 and custom mappings. Confirm Left Alt and cursor lock are enabled. Set F8 manually, turn locking off, quit completely and relaunch. Check that both choices persist.

## Profile matching

When enabled, EdgeDeck matches the foreground executable name at activation. Unlisted applications keep the selected Studio profile.

| Profile | Executables |
| --- | --- |
| Media | vlc.exe, mpv.exe, spotify.exe, wmplayer.exe, music.ui.exe |
| Browser | chrome.exe, msedge.exe, brave.exe, firefox.exe, opera.exe, vivaldi.exe |
| Creative | photoshop.exe, illustrator.exe, krita.exe, figma.exe, code.exe, blender.exe |

## Automated checks

Run `go test -cover .` for the gesture engine and configuration. On Windows this also checks Win32 structure sizes and required API exports. Run `go vet ./...` for static checks.

For browser checks, install Python Playwright and its Chromium runtime, then generate and serve the test fixture from the repository root.

```powershell
New-Item -ItemType Directory -Force dist
python tools/preview.py dist/index.html
python -m http.server 9366 --bind 127.0.0.1 --directory dist
```

In another terminal run `python tools/check_ui.py http://127.0.0.1:9366`. The suite exercises gesture recognition, settings, remapping, profile resets and responsive layouts. Browser checks never send Windows actions.

Run `python tools/package.py` from a clean checkout to generate both portable ZIPs and SHA-256 checksums under `dist`. This also checks the executable architecture, GUI subsystem, ZIP contents and Go vet results.
