# runs

Choose which apps start when you sign in to Windows. Open Settings to switch between English and Arabic and choose a theme.

**[Download runs for Windows x64](https://github.com/yukiless/runs/releases/latest/download/runs-Windows-x64.zip)** · [All releases](https://github.com/yukiless/runs/releases)

Extract the ZIP to a folder you can write to and open `runs.exe`. Requires Windows 10 or 11 and [Microsoft Edge WebView2](https://developer.microsoft.com/microsoft-edge/webview2/).

![The Logon view with example startup apps, switches and a protected Windows Security entry](docs/logon.png)

## Using runs

Click the gear to try the original purple theme or four designs inspired by Persona 5, Persona 4 Golden, Persona 3 Reload and The House in Fata Morgana. The theme changes instantly and stays selected when you reopen runs.

The illustrated themes open an animated menu. Select a section with the mouse or the arrow keys and Enter. Use Esc or the back arrow to return. The original runs theme opens directly to Logon. Each of the five tabs changes the scene. The menus use native runs controls styled after the games. Point at a menu item or use the arrow keys to preview it. Golden includes five animated clips. Windows reduced motion switches to static artwork.

Open Settings, select a game theme and expand Menu backgrounds. Select a menu item and choose a JPG, PNG or GIF. Select five files together to assign Logon, Apps, Tasks, Services and Drivers in file selection order. Images are limited to 12 MB and 4096 pixels per side. Small stills are scaled proportionally, up to 3×. Local choices are stored in `%LOCALAPPDATA%\runs\Motion`. Reset restores the selected item's default.

Opening Settings requests four preview images. Choosing a game theme loads additional static images as needed. They come from [ATLUS](https://persona.atlus.com/p5r/), [Persona 3 Reload](https://p3re.jp/) and the publishers’ [Persona 4 Golden](https://store.steampowered.com/app/1113000/) and [Fata Morgana](https://store.steampowered.com/app/303310/) Steam galleries. The hosts receive normal HTTPS requests without startup entries. Files are checked against [the image manifest](ui/gallery.json) and cached in `%LOCALAPPDATA%\runs\Art`. Offline, uncached scenes use theme colors. This unofficial project is unaffiliated with the publishers. Artwork belongs to its respective owners.

Use **−** to minimize to the Windows system tray. Click the runs icon near the clock to restore the window. **×** quits the app.

- **Logon** lets you change supported startup apps for your Windows account. Changes apply at the next sign-in.
- **Running apps** lets you ask a supported window to close. Save your work first.
- **Scheduled tasks, services and drivers** are read-only. A red lock marks a protected entry.

## Updates

The release build checks GitHub for a newer version at startup. Choose **Update now** to download it or **Later** to skip this launch. It verifies the download and the project's Ed25519 signature before replacing the executable. Choose **Restart runs** or reopen the app later to use the new version. The previous copy stays alongside it as `runs.exe.previous`.

After an update, **What’s new** appears once when you open the new version. Click the **runs** logo and choose **What’s new** to revisit any version. You can read the notes in English or Arabic, even offline.

Click **Check for updates** in the top bar to find and install the latest signed update immediately. The app keeps your startup list and settings on your PC. Update requests go to GitHub and do not include your startup entries.

## Building locally

Run `./build.ps1` with Go 1.26 on Windows. Local builds omit automatic updates. GitHub Actions builds, tests and signs releases from the main branch. The update signature is separate from Windows Authenticode.

## Publishing an update

Add a new entry at the top of [notes.json](internal/release/notes.json) with a higher version number and a short description of each change in English and Arabic. Pushing the changes to main publishes the same notes in the signed app and on GitHub Releases.
