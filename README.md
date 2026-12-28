# EdgeDeck

Turn your Windows touchpad into a control deck. Hold **F8**, slide along the right edge for volume, or draw a circle to open Task view. Lift your finger and release the key to finish.

**[Download the Windows preview](https://github.com/rnvwitha/EdgeDeck/releases/tag/v0.1.0-alpha.1)** · [Hardware test checklist](docs/testing.md) · [Build from source](#build-from-source)

![EdgeDeck's practice studio with three edge sliders, three buttons and a gesture binding editor](docs/studio.png)

## Try it in a minute

1. Download the **x64** ZIP for most Intel and AMD PCs or **ARM64** for Windows on Arm. Extract it and open **EdgeDeck.exe**. The app targets Windows 10 22H2 and Windows 11 with the [WebView2 Runtime](https://developer.microsoft.com/microsoft-edge/webview2/). No administrator access required.
2. In **Studio**, drag on the practice pad with your mouse. This simulates gestures without sending commands. You can also download the standalone **EdgeDeck-Demo.html** and open it locally in Edge or Chrome to try the same recognizer.
3. Enable **Settings → Test only**. Hold **F8** before touching the physical pad, slide one finger up the right edge, then lift and release. Look for **Volume up**. Turn off Test only when ready to control Windows.
4. Keep EdgeDeck open or minimized. Click **Active** to pause and release the activation key. Close the window to quit.

> **Alpha software.** The gesture logic and offline studio have automated tests. Physical touchpad input, system shortcuts, display control and the native window still need Windows hardware testing. These builds are unsigned.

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

Touchpad mode needs a Windows Precision Touchpad that exposes single-finger coordinates through Raw Input. Some drivers hide contacts or report them in a different format. Normal pointer movement and native taps can still happen during a gesture.

**No contact detected?** Choose **Settings → Input source → Screen edges**. Start your pointer at the desired edge of a monitor, hold the key, move, then release. To tap a button, position the pointer in its top zone and press and release without moving. This mode also works with a mouse.

Brightness uses Windows PowerShell and WMI on supported internal displays. External monitors usually need a different control method. Media seek depends on how the focused app handles arrow keys. Shortcuts may be blocked by elevated windows or a conflicting hotkey. Try another key from F6 through F10 or use Fn on a laptop.

## Local by design

EdgeDeck registers one activation hotkey. It only requests raw touchpad reports during a hold. Profiles and settings are stored in `%LOCALAPPDATA%\EdgeDeck\settings.json`. The app has no telemetry, account or remote service. The demo runs locally in the browser and forgets changes on reload.

## Build from source

Use Go 1.24.4 or newer. Run these commands in PowerShell from the project root.

```powershell
go mod verify
go generate .
go test ./...
go build -trimpath -ldflags="-s -w -H=windowsgui" -o EdgeDeck.exe .
```

For a non-Windows build host, run the generation step on your host before setting `GOOS=windows` and `GOARCH=amd64` or `arm64` for the final build. To generate the offline demo with Python 3, run `python tools/preview.py EdgeDeck-Demo.html`.

The Go recognizer in [gesture.go](gesture.go) serves both the Windows app and the WebAssembly demo. The Windows layer reads HID reports, updates the optional on-screen indicator and sends the chosen action. The embedded interface in [ui](ui/) uses no external assets at runtime.

Inspired by the four-edge interaction in [Rimpad for macOS](https://www.instagram.com/reel/DhfhCYIhHxC/). EdgeDeck is an independent Windows implementation. [Third-party notices](NOTICE.txt).
