#![cfg_attr(not(debug_assertions), windows_subsystem = "windows")]

mod local_library;

use std::{env, error::Error, path::PathBuf, sync::Mutex};

use tauri::{AppHandle, Manager, RunEvent, Url, WebviewUrl, WebviewWindowBuilder};

use local_library::{LocalLibrary, Places};

/// The lum this app runs, once someone opens the local library.
#[derive(Default)]
struct RunningLibrary(Mutex<Option<LocalLibrary>>);

fn main() -> Result<(), Box<dyn Error>> {
    let start = match env::args().nth(1) {
        Some(address) => WebviewUrl::External(Url::parse(&address)?),
        None => WebviewUrl::default(),
    };
    let app = tauri::Builder::default()
        // Two apps would run two lums over one library.
        .plugin(tauri_plugin_single_instance::init(|app, _, _| {
            show_window(app)
        }))
        .manage(RunningLibrary::default())
        .invoke_handler(tauri::generate_handler![open_local_library])
        .setup(move |app| {
            WebviewWindowBuilder::new(app, "main", start)
                .title("lum")
                .inner_size(1200.0, 800.0)
                .build()?;
            Ok(())
        })
        .build(tauri::generate_context!())?;
    app.run(|app, event| {
        if let RunEvent::Exit = event {
            close_local_library(app);
        }
    });
    Ok(())
}

fn show_window(app: &AppHandle) {
    if let Some(window) = app.get_webview_window("main") {
        let _ = window.unminimize();
        let _ = window.set_focus();
    }
}

/// Starts the library on this computer, unless it already runs, and answers
/// the address that opens it.
#[tauri::command(async)]
fn open_local_library(app: AppHandle) -> Result<Url, String> {
    let state = app.state::<RunningLibrary>();
    let mut running = state.0.lock().map_err(|error| error.to_string())?;
    if let Some(library) = running.as_mut()
        && library.is_running()
    {
        return Ok(library.entrance());
    }
    let library = start_local_library(&app).map_err(|error| error.to_string())?;
    Ok(running.insert(library).entrance())
}

fn start_local_library(app: &AppHandle) -> Result<LocalLibrary, Box<dyn Error>> {
    let paths = app.path();
    LocalLibrary::start(
        &lum_binary()?,
        &Places {
            data: paths.app_data_dir()?,
            config: paths.app_config_dir()?,
            logs: paths.app_log_dir()?,
        },
    )
}

/// The lum installed beside the app, or the one `LUM_BINARY` names.
fn lum_binary() -> Result<PathBuf, Box<dyn Error>> {
    if let Some(path) = env::var_os("LUM_BINARY") {
        return Ok(path.into());
    }
    Ok(env::current_exe()?.with_file_name("lum"))
}

/// Dropping the library closes lum's stdin, which stops it. It finishes its
/// jobs on its own, so closing the window never waits for them.
fn close_local_library(app: &AppHandle) {
    if let Ok(mut running) = app.state::<RunningLibrary>().0.lock() {
        running.take();
    }
}
