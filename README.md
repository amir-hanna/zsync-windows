# zsync for Windows

Update a large ISO without downloading it all over again. This unofficial **Windows x64** build of [zsync](https://github.com/cph6/zsync) scans an older file, reuses matching blocks and downloads the missing data. The more the two files have in common, the more bandwidth you save.

**[Download zsync.exe](https://github.com/amir-hanna/zsync-windows/releases/latest/download/zsync.exe)** · [SHA256SUMS](https://github.com/amir-hanna/zsync-windows/releases/latest/download/SHA256SUMS) · [All releases](https://github.com/amir-hanna/zsync-windows/releases)

## Features

- Run a single portable executable on Windows without installing WSL, Cygwin or Go.
- Download over HTTP or HTTPS, with TLS certificate verification enabled by default.
- Resume interrupted downloads using data from the previous `.part` file.

The publisher must provide a matching `.zsync` file and a server that supports HTTP range requests.

## Download and verify

The executable is unsigned. Download `zsync.exe` and `SHA256SUMS` from the same release. Check the executable’s hash in PowerShell.

```powershell
Get-FileHash .\zsync.exe -Algorithm SHA256
```

Compare the hash with the `zsync.exe` entry in `SHA256SUMS`. If they differ, do not run the executable.

## Update an Ubuntu ISO

This example updates an Ubuntu 26.04 Desktop daily build. Put your older ISO in the same folder as `zsync.exe` and replace `old.iso` with its filename. The separate output name keeps your original ISO intact.

```powershell
$url = 'https://cdimage.ubuntu.com/ubuntu/resolute/daily-live/current/resolute-desktop-amd64.iso.zsync'
.\zsync.exe -i ".\old.iso" -k .\new.iso.zsync -o .\new.iso $url
```
or if running from the old ISO's folder simply:
```powershell
.\zsync.exe 'https://cdimage.ubuntu.com/ubuntu/resolute/daily-live/current/resolute-desktop-amd64.iso.zsync'
```
zsync will rename the old iso after the new one is downloaded.

| Option | Purpose |
| --- | --- |
| `-i` | Read reusable data from an existing file. |
| `-k` | Save a local copy of the publisher’s metadata. |
| `-o` | Choose the output filename. |

**To resume**, keep `new.iso.part` in place and repeat the command. The `current` URL can move to a newer build. For a specific build, replace `current` with a date listed in the [Ubuntu daily archive](https://cdimage.ubuntu.com/ubuntu/resolute/daily-live/) before downloading.

**Verify the finished ISO** in PowerShell.

```powershell
Get-FileHash .\new.iso -Algorithm SHA256
```

Compare the result with the `resolute-desktop-amd64.iso` entry in Ubuntu’s [SHA256SUMS](https://cdimage.ubuntu.com/ubuntu/resolute/daily-live/current/SHA256SUMS) for the same build. If the daily image has changed, use the checksum file in the corresponding dated directory.

## Windows compatibility fix

On Windows, zsync 0.8.0 could fail before downloading because it tried to rename an open temporary file. This build closes the file before each rename and reopens it when more data needs to be written. See [CHANGES-WINDOWS](CHANGES-WINDOWS) for the full list of changes.

## Building from source

To reproduce the published build on Linux, use Go 1.27.5, Git and GNU gzip.

```bash
git clone --branch v0.8.0-winfix2 https://github.com/amir-hanna/zsync-windows.git
cd zsync-windows
bash build.sh
```

Compare the hashes in `dist/SHA256SUMS` with the published checksums. The executable also embeds its source archive. Run `.\zsync.exe -source` in an empty folder to extract it.

The [Windows release workflow](.github/workflows/release.yml) runs a [local HTTP transfer test](smoke/main.go) on Windows. It combines a partial download with a separate seed file, replaces an existing output file and checks the resulting file and saved metadata byte for byte.

## Acknowledgements and AI disclosure

Colin Phipps created [zsync](https://github.com/cph6/zsync). The Windows fix adapts the patch proposed by [mstan in upstream issue #26](https://github.com/cph6/zsync/issues/26).

OpenAI’s ChatGPT (Codex) helped adapt the patch, write the build and test automation, and prepare the documentation. The maintainer tested the original Windows fix by updating a 7.4 GB Ubuntu Desktop ISO from one daily build to the next.

## License

Copyright Colin Phipps and contributors. The modified zsync source is distributed under the [Artistic License 2.0](LICENSE). See [GO-LICENSE](GO-LICENSE) and [vendor](vendor/) for Go and dependency licenses.
