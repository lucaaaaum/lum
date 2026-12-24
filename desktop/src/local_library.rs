//! The library kept on this computer: a lum in local mode that the app runs.

use std::{
    error::Error,
    fmt::Write as _,
    fs::{self, File},
    io,
    net::{Ipv4Addr, TcpListener},
    path::{Path, PathBuf},
    process::{Child, Command, Stdio},
    thread::sleep,
    time::{Duration, Instant},
};

use tauri::Url;

/// How long a lum that is stopping gets to leave the port to the next one.
const PORT_WAIT: Duration = Duration::from_secs(3);

const POLL_INTERVAL: Duration = Duration::from_millis(50);

/// Where the local library keeps its files.
pub struct Places {
    pub data: PathBuf,
    pub config: PathBuf,
    pub logs: PathBuf,
}

pub struct LocalLibrary {
    lum: Child,
    address: Url,
    secret: String,
}

impl LocalLibrary {
    /// Starts lum and returns once it answers. A library may take long to
    /// migrate after an update, so only lum's own end stops the wait.
    pub fn start(lum: &Path, places: &Places) -> Result<Self, Box<dyn Error>> {
        for directory in [&places.data, &places.config, &places.logs] {
            fs::create_dir_all(directory)?;
        }
        let port = port_for(&places.data.join("port"))?;
        let secret = new_secret()?;
        let log_path = places.logs.join("lum.log");
        let log = File::create(&log_path)?;
        let child = Command::new(lum)
            .env("LUM_CONFIG_FILE", config_file(&places.config)?)
            .env("LUM_ADDR", format!("{}:{port}", Ipv4Addr::LOCALHOST))
            .env("LUM_DB_PATH", places.data.join("lum.db"))
            .env("LUM_DATA_DIR", places.data.join("books"))
            .env("LUM_LOCAL_SECRET", &secret)
            // Tokens end with this run, since the next one signs with another
            // secret, so none needs to expire while the app is open.
            .env("LUM_JWT_SECRET", new_secret()?)
            .env("LUM_JWT_TTL", "87600h")
            .env_remove("LUM_JWT_SECRET_FILE")
            .stdin(Stdio::piped())
            .stdout(log.try_clone()?)
            .stderr(log)
            .spawn()
            .map_err(|error| format!("{}: {error}", lum.display()))?;

        let mut library = Self {
            lum: child,
            address: Url::parse(&format!("http://{}:{port}/", Ipv4Addr::LOCALHOST))?,
            secret,
        };
        library.wait_until_it_answers(&log_path)?;
        Ok(library)
    }

    fn wait_until_it_answers(&mut self, log: &Path) -> Result<(), Box<dyn Error>> {
        let description = self.address.join("api/v1/server")?;
        while ureq::get(description.as_str()).call().is_err() {
            if let Some(status) = self.lum.try_wait()? {
                return Err(format!("lum stopped ({status}); see {}", log.display()).into());
            }
            sleep(POLL_INTERVAL);
        }
        Ok(())
    }

    pub fn address(&self) -> &Url {
        &self.address
    }

    pub fn secret(&self) -> &str {
        &self.secret
    }

    /// The address that opens a page of the library, with the secret in its
    /// fragment.
    pub fn entrance(&self, page: &str) -> Result<Url, Box<dyn Error>> {
        let mut entrance = self.address.join(page)?;
        entrance.set_fragment(Some(&format!("local={}", self.secret)));
        Ok(entrance)
    }

    pub fn is_running(&mut self) -> bool {
        matches!(self.lum.try_wait(), Ok(None))
    }
}

/// The interface keeps what belongs to this device by address, so the library
/// stays on the port it had while no other program takes it.
fn port_for(saved: &Path) -> io::Result<u16> {
    if let Some(port) = fs::read_to_string(saved)
        .ok()
        .and_then(|port| port.trim().parse().ok())
        && becomes_free(port)
    {
        return Ok(port);
    }
    let port = TcpListener::bind((Ipv4Addr::LOCALHOST, 0))?
        .local_addr()?
        .port();
    fs::write(saved, port.to_string())?;
    Ok(port)
}

fn becomes_free(port: u16) -> bool {
    let deadline = Instant::now() + PORT_WAIT;
    while TcpListener::bind((Ipv4Addr::LOCALHOST, port)).is_err() {
        if Instant::now() > deadline {
            return false;
        }
        sleep(POLL_INTERVAL);
    }
    true
}

fn new_secret() -> Result<String, getrandom::Error> {
    let mut bytes = [0; 32];
    getrandom::fill(&mut bytes)?;
    Ok(bytes.iter().fold(String::new(), |mut secret, byte| {
        let _ = write!(secret, "{byte:02x}");
        secret
    }))
}

/// The library's own settings file, so the one of a server on the same
/// computer never applies to it.
fn config_file(directory: &Path) -> io::Result<PathBuf> {
    let path = directory.join("lum.toml");
    if !path.exists() {
        File::create(&path)?;
    }
    Ok(path)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn keeps_the_port_between_starts() {
        let directory = tempfile::tempdir().unwrap();
        let saved = directory.path().join("port");
        let first = port_for(&saved).unwrap();
        assert_eq!(port_for(&saved).unwrap(), first);
    }

    #[test]
    fn leaves_a_port_another_program_holds() {
        let directory = tempfile::tempdir().unwrap();
        let saved = directory.path().join("port");
        let other = TcpListener::bind((Ipv4Addr::LOCALHOST, 0)).unwrap();
        let taken = other.local_addr().unwrap().port();
        fs::write(&saved, taken.to_string()).unwrap();
        assert_ne!(port_for(&saved).unwrap(), taken);
    }

    #[test]
    fn draws_a_new_secret_each_time() {
        let secret = new_secret().unwrap();
        assert_eq!(secret.len(), 64);
        assert_ne!(secret, new_secret().unwrap());
    }

    #[test]
    fn says_where_the_log_is_when_lum_stops() {
        let directory = tempfile::tempdir().unwrap();
        let places = Places {
            data: directory.path().join("data"),
            config: directory.path().join("config"),
            logs: directory.path().join("logs"),
        };
        let error = LocalLibrary::start(Path::new("false"), &places)
            .err()
            .expect("a lum that stops at once is no library");
        assert!(error.to_string().contains("lum.log"), "{error}");
    }
}
