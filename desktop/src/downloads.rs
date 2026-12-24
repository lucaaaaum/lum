//! Downloads, which the user names and places in the system's own dialog.

use std::{
    fs, io,
    path::{Path, PathBuf},
};

use tauri::{AppHandle, Manager, webview::DownloadEvent};
use tauri_plugin_dialog::{DialogExt, FilePath};

/// WebKitGTK wants the destination at once, before a dialog could answer, so
/// a download lands aside and moves to its place when it ends.
pub fn handle(app: &AppHandle, event: DownloadEvent) -> bool {
    match event {
        DownloadEvent::Requested { destination, .. } => match set_aside(app, destination) {
            Ok(aside) => {
                *destination = aside;
                true
            }
            Err(error) => {
                eprintln!("the download has nowhere to go: {error}");
                false
            }
        },
        DownloadEvent::Finished {
            path: Some(path),
            success,
            ..
        } => {
            if success {
                ask_where(app, path);
            } else {
                discard(&path);
            }
            true
        }
        _ => true,
    }
}

fn set_aside(app: &AppHandle, wanted: &Path) -> Result<PathBuf, Box<dyn std::error::Error>> {
    let mut bytes = [0; 8];
    getrandom::fill(&mut bytes)?;
    let directory = app
        .path()
        .app_cache_dir()?
        .join("downloads")
        .join(format!("{:016x}", u64::from_ne_bytes(bytes)));
    fs::create_dir_all(&directory)?;
    Ok(directory.join(wanted.file_name().unwrap_or("lum".as_ref())))
}

fn ask_where(app: &AppHandle, aside: PathBuf) {
    let name = aside
        .file_name()
        .unwrap_or_default()
        .to_string_lossy()
        .into_owned();
    let mut dialog = app.dialog().file().set_file_name(name);
    if let Some(window) = app.get_webview_window("main") {
        dialog = dialog.set_parent(&window);
    }
    let paths = app.path();
    if let Ok(directory) = paths.download_dir().or_else(|_| paths.home_dir()) {
        dialog = dialog.set_directory(directory);
    }
    dialog.save_file(move |chosen| {
        if let Some(place) = chosen.and_then(|place: FilePath| place.into_path().ok())
            && let Err(error) = move_file(&aside, &place)
        {
            eprintln!("{}: {error}", place.display());
        }
        discard(&aside);
    });
}

/// Renaming fails across file systems, such as onto a USB drive.
fn move_file(from: &Path, to: &Path) -> io::Result<()> {
    fs::rename(from, to).or_else(|_| fs::copy(from, to).map(|_| ()))
}

fn discard(aside: &Path) {
    if let Some(directory) = aside.parent() {
        let _ = fs::remove_dir_all(directory);
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn moves_a_download_over_an_older_one() {
        let directory = tempfile::tempdir().unwrap();
        let aside = directory.path().join("aside");
        let place = directory.path().join("dom-casmurro.epub");
        fs::write(&aside, "new").unwrap();
        fs::write(&place, "old").unwrap();
        move_file(&aside, &place).unwrap();
        assert_eq!(fs::read_to_string(&place).unwrap(), "new");
        assert!(!aside.exists());
    }
}
