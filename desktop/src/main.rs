#![cfg_attr(not(debug_assertions), windows_subsystem = "windows")]

mod libraries;
mod local_library;
mod menu;

use std::{env, error::Error, path::PathBuf, sync::Mutex};

use tauri::{AppHandle, Manager, RunEvent, Url, WebviewUrl, WebviewWindowBuilder, WindowEvent};

use libraries::{Last, Libraries, Refusal, find_server};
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
        .manage(menu::Zoom::default())
        .invoke_handler(tauri::generate_handler![
            saved_libraries,
            open_local_library,
            open_server,
            forget_server
        ])
        .on_menu_event(|app, event| menu::act(app, event.id().as_ref()))
        .on_window_event(|window, event| {
            if let WindowEvent::Resized(_) = event
                && let Some(window) = window.get_webview_window(window.label())
            {
                menu::follow_full_screen(&window);
            }
        })
        .setup(move |app| {
            app.set_menu(menu::build(app)?)?;
            let window = WebviewWindowBuilder::new(app, "main", start)
                .title("lum")
                .inner_size(1200.0, 800.0)
                .build()?;
            menu::keep_keys_while_hidden(&window)?;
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

#[tauri::command]
fn saved_libraries(app: AppHandle) -> Result<Libraries, String> {
    Ok(Libraries::read(&libraries_file(&app)?))
}

fn libraries_file(app: &AppHandle) -> Result<PathBuf, String> {
    app.path()
        .app_config_dir()
        .map(|directory| directory.join("libraries.json"))
        .map_err(|error| error.to_string())
}

/// Starts the library on this computer, unless it already runs, and answers
/// the address that opens it.
#[tauri::command(async)]
fn open_local_library(app: AppHandle) -> Result<Url, String> {
    remember(&app, |libraries| libraries.last = Some(Last::Local));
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

/// A list that cannot be saved is no reason to keep a library closed.
fn remember(app: &AppHandle, change: impl FnOnce(&mut Libraries)) {
    let Ok(path) = libraries_file(app) else {
        return;
    };
    let mut libraries = Libraries::read(&path);
    change(&mut libraries);
    if let Err(error) = libraries.write(&path) {
        eprintln!("{}: {error}", path.display());
    }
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

/// Finds the lum at `address`, remembers it and answers the page to open.
#[tauri::command(async)]
fn open_server(app: AppHandle, address: String) -> Result<Url, Refusal> {
    let (server, page) = find_server(&address)?;
    remember(&app, |libraries| libraries.open_server(server));
    Ok(page)
}

#[tauri::command]
fn forget_server(app: AppHandle, address: Url) {
    remember(&app, |libraries| libraries.forget_server(&address));
}

/// Dropping the library closes lum's stdin, which stops it. It finishes its
/// jobs on its own, so closing the window never waits for them.
fn close_local_library(app: &AppHandle) {
    if let Ok(mut running) = app.state::<RunningLibrary>().0.lock() {
        running.take();
    }
}
