//! Where the links of a library lead: its own pages stay in the window, and
//! any other opens in the user's browser.

use std::sync::Mutex;

use tauri::{AppHandle, Manager, Url};

/// The address of the library the window shows, once one is open.
#[derive(Default)]
pub struct OpenLibrary(pub Mutex<Option<Url>>);

/// Says whether the window may go to `address`, and opens it in the browser
/// when it may not.
pub fn stays(app: &AppHandle, address: &Url) -> bool {
    let library = app.state::<OpenLibrary>();
    let open = library.0.lock().ok().and_then(|open| open.clone());
    if belongs(address, open.as_ref()) {
        return true;
    }
    open_in_browser(address);
    false
}

/// The shell's pages, the frames the reader fills in place and the pages of
/// the library itself.
fn belongs(address: &Url, library: Option<&Url>) -> bool {
    match address.scheme() {
        "tauri" | "about" | "blob" => true,
        _ => library.is_some_and(|library| library.origin() == address.origin()),
    }
}

/// A book may link to anything, so only the web and messages leave the app:
/// never a file or another program's scheme.
pub fn open_in_browser(address: &Url) {
    if !matches!(address.scheme(), "http" | "https" | "mailto" | "tel") {
        return;
    }
    if let Err(error) = tauri_plugin_opener::open_url(address.as_str(), None::<&str>) {
        eprintln!("{address}: {error}");
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_the_open_library_stays_in_the_window() {
        let library = Url::parse("http://127.0.0.1:4321/").unwrap();
        for (address, expected) in [
            ("http://127.0.0.1:4321/documents", true),
            ("tauri://localhost/index.html?choose", true),
            ("about:srcdoc", true),
            ("http://127.0.0.1:4322/", false),
            ("https://pt.wikipedia.org/wiki/Capitu", false),
            ("file:///etc/passwd", false),
        ] {
            let address = Url::parse(address).unwrap();
            assert_eq!(belongs(&address, Some(&library)), expected, "{address}");
        }
        assert!(!belongs(&library, None));
    }
}
