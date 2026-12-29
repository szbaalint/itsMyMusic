# Changelog

## 0.3.3

- Estimate BPM and key offline for local MP3, WAV and FLAC files. Compare and save individual tags from the context menu or fill missing values in the Edit Tags preview.
- Try Spotify-only tracks in the mini player with Spotify Premium. Reconnect your account for playback permissions. Opening the track in your browser remains available.
- Back up the entire collection to a timestamped ZIP from the header. Preview the estimated size, download cloud-only files automatically and see when each collection was last backed up.
- Export asks before replacing an existing playlist. Replaced playlists, deleted folders and redundant audio files go to the Windows Recycle Bin.
- Export playlists in their current order to M3U or Traktor NML. Choose audio versions and optionally copy files to the destination folder or USB drive. Spotify-only tracks are flagged and skipped.
- Playlists now sort by file name by default. Choose Spotify order in a linked playlist’s header or drag tracks to save a manual order. Each playlist remembers its own setting.

- The Windows executable, title bar, and start page now share the same app icon.
- Available updates now appear as a highlighted button with the new version number.
- Opening Optimize from the header or context menu selects all subfolders of each selected folder. Uncheck and recheck the parent to select it alone.
- Every Optimize step now uses the same expanded layout as Edit Tags.

## 0.3.2

- Edit Tags shows live file counts. Select All, To update, Unchanged, or Skipped to review each group separately.
- Edit Tags now offers updates based on file and folder names when embedded tags cannot be read, across all supported audio formats.
- WAV files with binary NITR data can now be tagged without losing that data. Repeated-artist filenames can supply the album, track number, and title.
- Edit Tags recognizes untagged PCM WAV files with a standard 44-byte header and offers suggestions from the filename and folder.
- Open a file’s containing folder in File Explorer from the Folder column in Edit Tags, including for skipped files.
- Organize Folders suggests previously used main folders and matches existing folder names as you type, regardless of case.
- Filter the Folders view by download status or search a playlist by artist, title, and album.
- Select a playlist track to highlight matching and compatible Camelot keys. BPM values appear green within 2%, yellow above 2% through 5%, and red beyond 5%.
- Changing the destination folder or grouping now preserves your file conflict choices and custom filenames. Only new or invalidated conflicts need another decision.
- The interface now defaults to English. You can switch to Hungarian in Settings. The app remembers your choice after restart.
- Placeholder track numbers and years such as 0 or 0000 can now be replaced from the file or folder name. Vinyl positions such as A1 are kept and no longer prevent other tags from being saved.
- Tracks by artists whose names end in a period, such as Fred again.. or The Notorious B.I.G., can now be organized. Only the folder name omits the trailing period.
- WAV files with accented or special characters in older, non-Unicode tags can now be read and tagged. This also covers files with additional data chunks.
- Editing the artist no longer prevents a suggested title correction from being saved.
- If the app closes unexpectedly while moving files, playlists and folder marks are updated the next time you open a library.
- Cloud downloads can be stopped immediately, including in the optimization wizard. Playback controls and closing the app no longer wait for them to finish.
- Select several files with Ctrl + click or a range with Shift + click, then right-click to add them all to a playlist.
- Right-click a folder in the folder tree or the file list to add all its music, including subfolders, to a playlist. Tracks already in the playlist are skipped.

## 0.3.1

- When grouping by artist and album, the organizer now uses the album artist in collection folders too. This keeps tracks featuring guest artists together with the album cover.
- When identical files share a destination path, the organizer keeps one copy.
- If different files share a destination path, you can preview the tracks and keep one version or give each a unique name. Review the files marked for deletion before confirming.
- You can now analyze, edit, and save WAV tags. File details also show the sample rate, channel count, and bit depth.
- The player now streams uncompressed WAV audio as 16-bit PCM to prevent playback noise.

## 0.3.0

- In the Folders view, filter names and music tags as you type. Enter multiple words in any order.
- Filters now appear on the left, with action buttons aligned to the right below them.
- You can hide optimized folders in both the table and the folder tree. The filter shows how many subfolders are hidden.
- Search and playlists still use the full library while filters are active.

## 0.2.2

- Right-click a file or folder to rename it directly in the table.
- The app filters out invalid characters and preserves both items if the new name is already in use.

## 0.2.1

- The update button now downloads the installer, verifies its size and SHA-256 checksum, and launches it.
- If you use the earlier 0.2.1 release, update manually once.
- A Windows installer and a portable executable are now available as separate downloads.
- The installer can create a Start menu shortcut.

## 0.2.0

- Updated the version number to 0.2.0. Features are unchanged from the latest 0.1.1 release.

## 0.1.1

- You can enable checks for new stable versions in Settings. The update button opens the GitHub releases page.
- The Windows x64 desktop and console applications are available together in one ZIP archive.
