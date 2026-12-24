#![cfg_attr(not(debug_assertions), windows_subsystem = "windows")]

mod downloads;
mod libraries;
mod links;
mod local_library;
mod menu;
mod opened_books;

use std::{
    env,
    error::Error,
    mem,
    path::{Path, PathBuf},
    sync::Mutex,
};

use serde::Serialize;
use tauri::{
    App, AppHandle, Manager, RunEvent, Url, WebviewUrl, WebviewWindowBuilder, WindowEvent,
    webview::NewWindowResponse,
};
use tauri_plugin_window_state::StateFlags;

use libraries::{Last, Libraries, find_server};
use links::OpenLibrary;
use local_library::{LocalLibrary, Places};
use opened_books::{Request, Shelf};

/// The lum this app runs, once someone opens the local library.
#[derive(Default)]
struct RunningLibrary(Mutex<Option<LocalLibrary>>);

/// Books someone opened that the shell's page has yet to ask for.
#[derive(Default)]
struct WaitingBooks(Mutex<Vec<PathBuf>>);

const SHELL: &str = "tauri://localhost/index.html";

fn main() -> Result<(), Box<dyn Error>> {
    let app = tauri::Builder::default()
        // Two apps would run two lums over one library.
        .plugin(tauri_plugin_single_instance::init(
            |app, arguments, directory| {
                let arguments = arguments.into_iter().skip(1).map(Into::into);
                show_window(app);
                if let Some(request) = Request::from_arguments(arguments, Path::new(&directory)) {
                    show_request(app, request);
                }
            },
        ))
        .plugin(tauri_plugin_dialog::init())
        .plugin(
            tauri_plugin_window_state::Builder::new()
                .with_state_flags(StateFlags::SIZE | StateFlags::POSITION | StateFlags::MAXIMIZED)
                .build(),
        )
        .manage(RunningLibrary::default())
        .manage(WaitingBooks::default())
        .manage(OpenLibrary::default())
        .manage(menu::Zoom::default())
        .invoke_handler(tauri::generate_handler![
            saved_libraries,
            open_local_library,
            open_waiting_books,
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
        .setup(|app| {
            app.set_menu(menu::build(app)?)?;
            open_window(app)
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

fn show_request(app: &AppHandle, request: Request) {
    if let (Some(window), Ok(address)) = (
        app.get_webview_window("main"),
        address_for(app, request).parse(),
    ) {
        let _ = window.navigate(address);
    }
}

/// The page that answers a request: the library itself, or the shell's, which
/// asks for the books and says what became of them.
fn address_for(app: &AppHandle, request: Request) -> String {
    match request {
        Request::Library(address) => {
            note_open(app, &address);
            address.into()
        }
        Request::Books(books) => {
            if let Ok(mut waiting) = app.state::<WaitingBooks>().0.lock() {
                waiting.extend(books);
            }
            format!("{SHELL}?books")
        }
    }
}

fn note_open(app: &AppHandle, address: &Url) {
    if let Ok(mut open) = app.state::<OpenLibrary>().0.lock() {
        *open = Some(address.clone());
    }
}

fn open_window(app: &App) -> Result<(), Box<dyn Error>> {
    let handle = app.handle();
    let request = Request::from_arguments(env::args_os().skip(1), &env::current_dir()?);
    let start = match request {
        Some(request) => address_for(handle, request),
        None => SHELL.into(),
    };
    let (navigating, downloading) = (handle.clone(), handle.clone());
    let window = WebviewWindowBuilder::new(app, "main", web_view_url(start.parse()?))
        .title("lum")
        .inner_size(1200.0, 800.0)
        .on_navigation(move |address| links::stays(&navigating, address))
        .on_new_window(|address, _| {
            links::open_in_browser(&address);
            NewWindowResponse::Deny
        })
        .on_download(move |_, event| downloads::handle(&downloading, event))
        .build()?;
    menu::keep_keys_while_hidden(&window)?;
    Ok(())
}

fn web_view_url(address: Url) -> WebviewUrl {
    match address.scheme() {
        "tauri" => WebviewUrl::CustomProtocol(address),
        _ => WebviewUrl::External(address),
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

/// Why a library or a book did not open: the key of the message that explains
/// it, and what it is about.
#[derive(Serialize)]
struct Failure {
    message: &'static str,
    detail: String,
}

impl From<Box<dyn Error>> for Failure {
    fn from(error: Box<dyn Error>) -> Self {
        match error.downcast_ref::<opened_books::Refusal>() {
            Some(refusal) => {
                let (message, name) = refusal.parts();
                Self {
                    message,
                    detail: name.into(),
                }
            }
            None => Self {
                message: "failed",
                detail: error.to_string(),
            },
        }
    }
}

/// Starts the library on this computer, unless it already runs, and answers
/// the address that opens it.
#[tauri::command(async)]
fn open_local_library(app: AppHandle) -> Result<Url, Failure> {
    remember(&app, |libraries| libraries.last = Some(Last::Local));
    let entrance = with_local_library(&app, |library| library.entrance(""))?;
    note_open(&app, &entrance);
    Ok(entrance)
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

fn with_local_library<T>(
    app: &AppHandle,
    work: impl FnOnce(&LocalLibrary) -> Result<T, Box<dyn Error>>,
) -> Result<T, Box<dyn Error>> {
    let state = app.state::<RunningLibrary>();
    let mut running = state.0.lock().map_err(|error| error.to_string())?;
    if let Some(library) = running.as_mut()
        && library.is_running()
    {
        return work(library);
    }
    work(running.insert(start_local_library(app)?))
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

/// Puts the books someone opened in the local library and answers where to
/// read them: the book itself, or the documents when there are several. The
/// library that opens by itself stays the one the user chose.
#[tauri::command(async)]
fn open_waiting_books(app: AppHandle) -> Result<Url, Failure> {
    let books = app
        .state::<WaitingBooks>()
        .0
        .lock()
        .map(|mut waiting| mem::take(&mut *waiting))
        .unwrap_or_default();
    let entrance = with_local_library(&app, |library| {
        let shelf = Shelf::enter(library.address(), library.secret())?;
        let documents = books
            .iter()
            .map(|book| shelf.document_for(book))
            .collect::<Result<Vec<_>, _>>()?;
        library.entrance(&match documents.as_slice() {
            [document] => format!("documents/{document}/read"),
            _ => "documents".into(),
        })
    })?;
    note_open(&app, &entrance);
    Ok(entrance)
}

/// Finds the lum at `address`, remembers it and answers the page to open.
#[tauri::command(async)]
fn open_server(app: AppHandle, address: String) -> Result<Url, libraries::Refusal> {
    let (server, page) = find_server(&address)?;
    remember(&app, |libraries| libraries.open_server(server));
    note_open(&app, &page);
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
