# runs

Choose which apps start when you sign in to Windows. Open Settings to switch between English and Arabic and choose a theme.

**[Download runs for Windows x64](https://github.com/yukiless/runs/releases/latest/download/runs-Windows-x64.zip)** · [All releases](https://github.com/yukiless/runs/releases)

Extract the ZIP to a folder you can write to and open `runs.exe`. Requires Windows 10 or 11 and [Microsoft Edge WebView2](https://developer.microsoft.com/microsoft-edge/webview2/).

![The Logon view with example startup apps, switches and a protected Windows Security entry](docs/logon.png)

## Using runs

Click the gear to try the original purple theme or four designs inspired by Persona 5, Persona 4, Persona 3 and The House in Fata Morgana. The theme changes instantly and stays selected when you reopen runs.

The illustrated themes open an animated menu. Select a section with the mouse or the arrow keys and Enter. Use Esc or the back arrow to return. The original runs theme opens directly to Logon. The artwork is adapted from reference images for this unofficial project.

Use **−** to minimize to the Windows system tray. Click the runs icon near the clock to restore the window. **×** quits the app.

- **Logon** lets you change supported startup apps for your Windows account. Changes apply at the next sign-in.
- **Running apps** lets you ask a supported window to close. Save your work first.
- **Scheduled tasks, services and drivers** are read-only. A red lock marks a protected entry.

## Updates

The release build checks GitHub when it opens. It verifies the download and the project's Ed25519 signature before replacing the executable. Reopen runs to use the new version. The previous copy stays alongside it as `runs.exe.previous`.

After an update, **What’s new** appears once when you open the new version. Click the **runs** logo and choose **What’s new** to revisit any version. You can read the notes in English or Arabic, even offline.

Click the **runs** logo to check manually. The app keeps your startup list and settings on your PC. Update requests go to GitHub and do not include your startup entries.

## Building locally

Run `./build.ps1` with Go 1.26 on Windows. Local builds omit automatic updates. GitHub Actions builds, tests and signs releases from the main branch. The update signature is separate from Windows Authenticode.

## Publishing an update

Add a new entry at the top of [notes.json](internal/release/notes.json) with a higher version number and a short description of each change in English and Arabic. Pushing the changes to main publishes the same notes in the signed app and on GitHub Releases.
