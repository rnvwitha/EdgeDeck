# EdgeDeck

Turn your Windows touchpad into a control deck. Hold **Left Alt**, slide along the right edge for volume, or draw a circle to open Task view. Lift your finger and release the key to finish.

**[Download the Windows preview](https://github.com/rnvwitha/EdgeDeck/releases/tag/v0.1.0-alpha.2)** · [Hardware test checklist](docs/testing.md) · [Build from source](#build-from-source)

![EdgeDeck Studio with three edge sliders, three buttons and a gesture binding editor](docs/studio.png)

## Try it in a minute

1. Download the **x64** ZIP for most Intel and AMD PCs or **ARM64** for Windows on Arm. Extract it and open **EdgeDeck.exe**. The app targets Windows 10 22H2 and Windows 11 with the [WebView2 Runtime](https://developer.microsoft.com/microsoft-edge/webview2/). No administrator access required.
2. **Live by default.** Drag or tap the Studio control pad to run real Windows commands. To see labels without triggering commands, enable **Settings → Test only**. If upgrading, turn off Test only and resume gestures if they were previously disabled.
3. For a shortcut in another app, focus that app first. Hold **Left Alt**, slide one finger a short distance up the right edge, then lift and release. Your pointer should stay in place and the volume should increase. Controls used directly inside Studio send shortcuts to Studio.
4. Click **X** to hide EdgeDeck in the Windows notification area. Gestures remain ready in the background. Click its tray icon or open the executable again to return to Studio. Right-click the icon to pause, resume or quit.

> **Alpha software.** The gesture logic, action dispatch and Studio interface have automated tests. Physical touchpad input, system shortcuts, display control and the native window still need Windows hardware testing. These builds are unsigned.

## Activation and cursor lock

Hold **Left Alt** before starting a gesture. The pointer stays at its starting point in both Touchpad and Screen edges modes. Screen edges uses a separate internal position to follow movement. Release the key to move normally. Turn off **Settings → Lock cursor during gestures** if you prefer a moving pointer.

Press the other key in a shortcut such as Alt+Tab before starting a gesture. Once a gesture starts, EdgeDeck releases the Alt modifier in Windows so the assigned command can run on its own. Release and press Alt again before using another keyboard shortcut. Right Alt and AltGr stay available.

Upgrading from alpha 1? Quit the old version first. The previous F8 default switches to Left Alt and cursor lock starts enabled. Existing profiles and other function-key choices are retained. You can choose F6–F10 in Settings. Closing to the tray lasts for the current session and does not enable startup at sign-in.

## Twelve bindings per profile

| Gesture | Everyday default |
| --- | --- |
| Slide on the left edge | Brightness |
| Slide on the right edge | Volume |
| Slide along the bottom | Seek with left and right arrow keys |
| Tap one of the three top buttons | Snipping Tool, play / pause, mute |
| Draw a clockwise or counterclockwise circle | Task view or show desktop |
| Swipe left or right in the center | Snap the active window |
| Swipe up or down in the center | Maximize or restore / minimize |

Each gesture starts in one zone and stays there until you lift. The side sliders own all four corners. Tap inside the middle section of the top edge for the three buttons.

### One pad, four layouts

- **Everyday** controls Windows, audio and the built-in display.
- **Media** puts track skipping, playback, seeking and full screen together.
- **Browser** switches tabs, changes zoom and navigates history.
- **Creative** puts undo, redo, save and clipboard shortcuts under one hand.

Click any binding to change it. Choose paired commands for edge sliders, or assign a single action or custom shortcut to a button, circle or swipe. Custom shortcuts support Ctrl or Alt, optional Shift, and one letter or digit. Tune the edge width, step distance, direction, on-screen feedback and activation key in Settings.

**App-specific profiles** check the foreground program when you press the activation key. The selected profile stays in effect for unrecognized apps. See [the supported programs](docs/testing.md#profile-matching).

## Compatibility

Touchpad mode needs a Windows Precision Touchpad that exposes single-finger coordinates through Raw Input. Some drivers hide contacts or report them in a different format. Cursor lock applies to pointer movement from all mice and touchpads while the key is held. Native clicks, taps and scrolling can still occur. A 60-second safety timeout cancels a continuous hold.

**No contact detected?** Choose **Settings → Input source → Screen edges**. Start your pointer at the desired edge of a monitor, hold the key, move, then release. To tap a button, position the pointer in its top zone and press and release without moving. This mode also works with a mouse.

Brightness uses Windows PowerShell and WMI on supported internal displays. External monitors usually need a different control method. Media seek depends on how the focused app handles arrow keys. Shortcuts may be blocked by elevated windows or a conflicting hotkey. Try another key from F6 through F10 or use Fn on a laptop.

## Local by design

In Left Alt mode, a Windows keyboard hook distinguishes Left Alt from other key presses so ordinary shortcuts can cancel activation. It does not record keystrokes. Function-key mode uses a registered hotkey instead. A temporary movement hook locks the cursor during a hold. EdgeDeck only requests raw touchpad reports during a touchpad hold. Profiles and settings are stored in `%LOCALAPPDATA%\EdgeDeck\settings.json`. The app has no telemetry, account or remote service.

## Build from source

Use Go 1.24.4 or newer. Run these commands in PowerShell from the project root.

```powershell
go mod verify
go generate .
go test ./...
go build -trimpath -ldflags="-s -w -H=windowsgui" -o EdgeDeck.exe .
```

For a non-Windows build host, run the generation step on your host before setting `GOOS=windows` and `GOARCH=amd64` or `arm64` for the final build.

The Go recognizer in [gesture.go](gesture.go) handles physical touchpad input, screen edges and the Studio pad. The Windows layer reads HID reports, updates the optional on-screen indicator and sends the chosen action. The embedded interface in [ui](ui/) uses no external assets at runtime.

Inspired by the four-edge interaction in [Rimpad for macOS](https://www.instagram.com/reel/DhfhCYIhHxC/). EdgeDeck is an independent Windows implementation. [Third-party notices](NOTICE.txt).
