//! The menu bar, whose actions work over any library, whatever its version.

use std::env;

use tauri::{
    App, AppHandle, Manager, Url, WebviewWindow,
    menu::{Menu, MenuBuilder, MenuItemBuilder, SubmenuBuilder},
};

const CHOOSE: &str = "tauri://localhost/index.html?choose";

const ZOOM_STEPS: [f64; 9] = [0.5, 0.67, 0.8, 0.9, 1.0, 1.1, 1.25, 1.5, 2.0];
const NO_ZOOM: usize = 4;

/// How far the window is zoomed, as a place in `ZOOM_STEPS`.
pub struct Zoom(pub std::sync::Mutex<usize>);

impl Default for Zoom {
    fn default() -> Self {
        Self(std::sync::Mutex::new(NO_ZOOM))
    }
}

struct Labels {
    library: &'static str,
    libraries: &'static str,
    quit: &'static str,
    view: &'static str,
    reload: &'static str,
    zoom_in: &'static str,
    zoom_out: &'static str,
    zoom_reset: &'static str,
    full_screen: &'static str,
}

const ENGLISH: Labels = Labels {
    library: "Library",
    libraries: "Switch library…",
    quit: "Quit",
    view: "View",
    reload: "Reload",
    zoom_in: "Zoom in",
    zoom_out: "Zoom out",
    zoom_reset: "Actual size",
    full_screen: "Full screen",
};

const PORTUGUESE: Labels = Labels {
    library: "Biblioteca",
    libraries: "Trocar de biblioteca…",
    quit: "Sair",
    view: "Exibir",
    reload: "Recarregar",
    zoom_in: "Aumentar",
    zoom_out: "Diminuir",
    zoom_reset: "Tamanho real",
    full_screen: "Tela cheia",
};

pub fn build(app: &App) -> tauri::Result<Menu<tauri::Wry>> {
    let labels = labels_for(&language());
    let item = |id: &str, label: &str, keys: &str| {
        MenuItemBuilder::with_id(id, label)
            .accelerator(keys)
            .build(app)
    };
    let library = SubmenuBuilder::new(app, labels.library)
        .item(&item("libraries", labels.libraries, "CmdOrCtrl+Shift+L")?)
        .separator()
        .item(&item("quit", labels.quit, "CmdOrCtrl+Q")?)
        .build()?;
    let view = SubmenuBuilder::new(app, labels.view)
        .item(&item("reload", labels.reload, "CmdOrCtrl+R")?)
        .separator()
        .item(&item("zoom_in", labels.zoom_in, "CmdOrCtrl+=")?)
        .item(&item("zoom_out", labels.zoom_out, "CmdOrCtrl+-")?)
        .item(&item("zoom_reset", labels.zoom_reset, "CmdOrCtrl+0")?)
        .separator()
        .item(&item("full_screen", labels.full_screen, "F11")?)
        .build()?;
    MenuBuilder::new(app).items(&[&library, &view]).build()
}

/// The first language the environment names (POSIX, "Environment Variables").
fn language() -> String {
    ["LC_ALL", "LC_MESSAGES", "LANG"]
        .iter()
        .filter_map(|name| env::var(name).ok())
        .find(|value| !value.is_empty())
        .unwrap_or_default()
}

fn labels_for(language: &str) -> &'static Labels {
    if language.to_lowercase().starts_with("pt") {
        &PORTUGUESE
    } else {
        &ENGLISH
    }
}

pub fn act(app: &AppHandle, action: &str) {
    let Some(window) = app.get_webview_window("main") else {
        return;
    };
    let _ = match action {
        "libraries" => choose_library(&window),
        "quit" => {
            app.exit(0);
            Ok(())
        }
        "reload" => window.reload(),
        "zoom_in" => zoom(&window, |step| step + 1),
        "zoom_out" => zoom(&window, |step| step.saturating_sub(1)),
        "zoom_reset" => zoom(&window, |_| NO_ZOOM),
        "full_screen" => toggle_full_screen(&window),
        _ => Ok(()),
    };
}

fn choose_library(window: &WebviewWindow) -> tauri::Result<()> {
    window.navigate(Url::parse(CHOOSE).expect("the shell's own address"))
}

fn zoom(window: &WebviewWindow, change: impl Fn(usize) -> usize) -> tauri::Result<()> {
    let state = window.state::<Zoom>();
    let Ok(mut step) = state.0.lock() else {
        return Ok(());
    };
    *step = change(*step).min(ZOOM_STEPS.len() - 1);
    window.set_zoom(ZOOM_STEPS[*step])
}

fn toggle_full_screen(window: &WebviewWindow) -> tauri::Result<()> {
    window.set_fullscreen(!window.is_fullscreen()?)
}

/// A book in full screen, by the menu or by the reader's own button, leaves
/// no bar over it.
pub fn follow_full_screen(window: &WebviewWindow) {
    let Ok(full_screen) = window.is_fullscreen() else {
        return;
    };
    let _ = if full_screen {
        window.hide_menu()
    } else {
        window.show_menu()
    };
}

/// GTK turns the keys of a hidden menu off, which would leave no way out of
/// full screen.
#[cfg(target_os = "linux")]
pub fn keep_keys_while_hidden(window: &WebviewWindow) -> tauri::Result<()> {
    use gtk::prelude::*;

    fn keep_keys(widget: &gtk::Widget) {
        if let Some(item) = widget.downcast_ref::<gtk::MenuItem>() {
            item.connect_can_activate_accel(|_, _| true);
            if let Some(submenu) = item.submenu() {
                keep_keys(&submenu);
            }
        } else if let Some(container) = widget.downcast_ref::<gtk::Container>() {
            container.children().iter().for_each(keep_keys);
        }
    }

    keep_keys(window.default_vbox()?.upcast_ref());
    Ok(())
}

#[cfg(not(target_os = "linux"))]
pub fn keep_keys_while_hidden(_: &WebviewWindow) -> tauri::Result<()> {
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn speaks_the_language_of_the_environment() {
        for (language, quit) in [
            ("pt_BR.UTF-8", "Sair"),
            ("pt_PT", "Sair"),
            ("en_US.UTF-8", "Quit"),
            ("C", "Quit"),
            ("", "Quit"),
        ] {
            assert_eq!(labels_for(language).quit, quit, "{language}");
        }
    }
}
