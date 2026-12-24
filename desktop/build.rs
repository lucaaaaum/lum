fn main() {
    // Declaring the app's own commands puts them under the capabilities, which
    // allow them to the shell's pages and refuse them to a server's.
    let commands = tauri_build::AppManifest::new().commands(&[
        "saved_libraries",
        "open_local_library",
        "open_waiting_books",
        "open_server",
        "forget_server",
    ]);
    tauri_build::try_build(tauri_build::Attributes::new().app_manifest(commands))
        .expect("failed to prepare the build");
}
