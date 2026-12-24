#![cfg_attr(not(debug_assertions), windows_subsystem = "windows")]

use std::error::Error;

use tauri::{Url, WebviewUrl, WebviewWindowBuilder};

fn main() -> Result<(), Box<dyn Error>> {
    run(std::env::args().nth(1))
}

/// Opens the lum at `address`, in the interface that lum itself serves, so the
/// interface and the API are always the same version and origin.
fn run(address: Option<String>) -> Result<(), Box<dyn Error>> {
    let address = Url::parse(&address.ok_or("usage: lum-desktop <address of a lum>")?)?;
    tauri::Builder::default()
        .setup(move |app| {
            WebviewWindowBuilder::new(app, "library", WebviewUrl::External(address))
                .title("lum")
                .inner_size(1200.0, 800.0)
                .build()?;
            Ok(())
        })
        .run(tauri::generate_context!())?;
    Ok(())
}
