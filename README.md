# zsync for Windows

An unofficial, portable Windows x64 build of [Colin Phipps’s zsync](https://github.com/cph6/zsync). Reuse blocks from an older ISO and download only the missing data from a server offering a matching .zsync file and HTTP range requests. HTTPS also supported.

## Download and verify

Open **Releases** and download **zsync.exe** and **SHA256SUMS**. The executable is unsigned. In PowerShell, compare the following hash with the zsync.exe entry in SHA256SUMS before running it.

~~~powershell
Get-FileHash .\zsync.exe -Algorithm SHA256
.\zsync.exe -V
~~~

## Update an ISO

Replace the example URL and filenames with your distribution’s details. Use a separate output name to preserve the old ISO.

~~~powershell
.\zsync.exe -i .\old.iso -k .\new.iso.zsync -o .\new.iso https://example.org/new.iso.zsync
Get-FileHash .\new.iso -Algorithm SHA256
~~~

Check the final ISO against the publisher’s authenticated SHA-256. To resume an interrupted transfer, keep the .part file and use the same output name and matching metadata. A moving daily URL can change between attempts.

## What changed

The client closes its temporary file before renaming it on Windows. The fix is adapted from [mstan’s report and patch in issue 26](https://github.com/cph6/zsync/issues/26). See [CHANGES-WINDOWS](CHANGES-WINDOWS) for all changes. The executable exports its source with `-source` in an empty directory.

## Rebuild and test

In a clean Linux Git checkout of the release tag with Go 1.27.5, GNU gzip and Git, run `bash build.sh`. The script embeds a Git archive of HEAD and writes the Windows client and checksums to dist. Compare with the published checksums. From an extracted release source archive instead, copy the original zsync-source.tar.gz into cmd/zsync/ and run the following in Bash.

~~~bash
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -buildvcs=false -mod=vendor -trimpath -ldflags="-s -w" -o zsync.exe ./cmd/zsync
~~~

The manually started **Windows release** workflow runs a localhost transfer test on Windows before publishing. The test checks a partial file, seed input, output replacement, metadata, source extraction and exact output bytes. It does not cover every server, large ISO or filesystem. See [upstream documentation](UPSTREAM.md) and [test notes](testing.md).

## Publishing this version

From the default branch, select **Actions → Windows release → Run workflow**. After tests pass, GitHub creates the tag and release `v0.8.0-winfix2` for the tested commit. No personal access token or signing key is needed. The workflow does not overwrite existing tags.

## License

Copyright Colin Phipps and contributors. Modified zsync source is available under the [Artistic License 2.0](LICENSE). See GO-LICENSE and the license files under vendor for Go and dependency notices.

## Acknowledgements and AI disclosure

This project is based on the original zsync by Colin Phipps and incorporates a Windows compatibility fix adapted from issue #26.

The Windows adaptation, build automation, testing infrastructure and documentation were developed with the assistance of OpenAI's ChatGPT (Codex).

The Windows build has been tested with a real-world Ubuntu Desktop ISO update of approximately 7.4 GB. Automated Windows testing and reproducible builds are also provided.
