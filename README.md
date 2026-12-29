# runs

Choose which apps start when you sign in to Windows. Switch between English and Arabic from the top of the window.

**[Download runs for Windows x64](https://github.com/yukiless/runs/releases/latest/download/runs-Windows-x64.zip)** · [All releases](https://github.com/yukiless/runs/releases)

Extract the ZIP to a folder you can write to and open `runs.exe`. Requires Windows 10 or 11 and [Microsoft Edge WebView2](https://developer.microsoft.com/microsoft-edge/webview2/).

![The Logon view with example startup apps, switches and a protected Windows Security entry](docs/logon.png)

## Using runs

- **Logon** lets you change supported startup apps for your Windows account. Changes apply at the next sign-in.
- **Running apps** lets you ask a supported window to close. Save your work first.
- **Scheduled tasks, services and drivers** are read-only. A red lock marks a protected entry.

## Updates

The release build checks GitHub when it opens. It verifies the download and the project's Ed25519 signature before replacing the executable. Reopen runs to use the new version. The previous copy stays alongside it as `runs.exe.previous`.

Click the **runs** logo to check manually. The app keeps your startup list and settings on your PC. Update requests go to GitHub and do not include your startup entries.

## Building locally

Run `./build.ps1` with Go 1.26 on Windows. Local builds omit automatic updates. GitHub Actions builds, tests and signs releases from the main branch. The update signature is separate from Windows Authenticode.
