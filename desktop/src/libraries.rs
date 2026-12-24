//! The libraries the app opens: the one on this computer and the servers it
//! remembers.

use std::{
    fs, io,
    path::{Path, PathBuf},
    time::Duration,
};

use serde::{Deserialize, Serialize};
use tauri::Url;

const ANSWER_TIMEOUT: Duration = Duration::from_secs(10);

/// The largest description of a lum the app reads.
const DESCRIPTION_LIMIT: u64 = 64 * 1024;

#[derive(Clone, Debug, PartialEq, Serialize, Deserialize)]
pub struct Server {
    /// The root of the server, which names it: two libraries never share one.
    pub address: Url,
    /// What the server calls itself.
    pub name: String,
}

#[derive(Clone, Debug, PartialEq, Serialize, Deserialize)]
#[serde(rename_all = "snake_case")]
pub enum Last {
    Local,
    Server(Url),
}

/// What the app remembers between starts.
#[derive(Clone, Debug, Default, PartialEq, Serialize, Deserialize)]
#[serde(default)]
pub struct Libraries {
    /// The one opened last, which the app opens by itself next time.
    pub last: Option<Last>,
    pub servers: Vec<Server>,
}

impl Libraries {
    /// A file that is missing or damaged only costs the user their list.
    pub fn read(path: &Path) -> Self {
        fs::read(path)
            .ok()
            .and_then(|content| serde_json::from_slice(&content).ok())
            .unwrap_or_default()
    }

    /// Replaces the file whole, so a crash never leaves half of it.
    pub fn write(&self, path: &Path) -> io::Result<()> {
        if let Some(directory) = path.parent() {
            fs::create_dir_all(directory)?;
        }
        let unfinished: PathBuf = path.with_extension("json.new");
        fs::write(&unfinished, serde_json::to_vec_pretty(self)?)?;
        fs::rename(unfinished, path)
    }

    pub fn open_server(&mut self, server: Server) {
        self.last = Some(Last::Server(server.address.clone()));
        match self
            .servers
            .iter_mut()
            .find(|known| known.address == server.address)
        {
            Some(known) => *known = server,
            None => self.servers.push(server),
        }
    }

    pub fn forget_server(&mut self, address: &Url) {
        self.servers.retain(|server| server.address != *address);
        if self.last == Some(Last::Server(address.clone())) {
            self.last = None;
        }
    }
}

/// Why an address opens no library, as the shell's page explains it.
#[derive(Debug, PartialEq, Serialize)]
#[serde(rename_all = "snake_case")]
pub enum Refusal {
    InvalidAddress,
    Unreachable,
    NotLum,
}

/// Finds the lum at an address as people write it, and the page of it that
/// the address opens, such as an invitation's.
pub fn find_server(written: &str) -> Result<(Server, Url), Refusal> {
    let mut refusal = Refusal::InvalidAddress;
    for page in candidates(written) {
        let mut address = page.clone();
        address.set_path("/");
        address.set_query(None);
        address.set_fragment(None);
        match name_of(&address) {
            Ok(name) => return Ok((Server { address, name }, page)),
            Err(reason) => refusal = reason,
        }
    }
    Err(refusal)
}

/// Without a scheme, the address is tried over TLS first.
fn candidates(written: &str) -> Vec<Url> {
    let written = written.trim();
    let addresses = if written.contains("://") {
        vec![written.to_owned()]
    } else {
        vec![format!("https://{written}"), format!("http://{written}")]
    };
    addresses
        .iter()
        .filter_map(|address| Url::parse(address).ok())
        .filter(|address| matches!(address.scheme(), "http" | "https") && address.has_host())
        .collect()
}

#[derive(Deserialize)]
struct Description {
    name: String,
    #[serde(rename = "needs_setup")]
    _needs_setup: bool,
}

fn name_of(address: &Url) -> Result<String, Refusal> {
    let description = address
        .join("api/v1/server")
        .map_err(|_| Refusal::InvalidAddress)?;
    let agent: ureq::Agent = ureq::Agent::config_builder()
        .timeout_global(Some(ANSWER_TIMEOUT))
        .http_status_as_error(false)
        .build()
        .into();
    let mut response = agent
        .get(description.as_str())
        .call()
        .map_err(|_| Refusal::Unreachable)?;
    let body = response
        .body_mut()
        .with_config()
        .limit(DESCRIPTION_LIMIT)
        .read_to_vec()
        .map_err(|_| Refusal::NotLum)?;
    serde_json::from_slice::<Description>(&body)
        .map(|description| description.name)
        .map_err(|_| Refusal::NotLum)
}

#[cfg(test)]
mod tests {
    use super::*;

    fn server(address: &str, name: &str) -> Server {
        Server {
            address: Url::parse(address).unwrap(),
            name: name.into(),
        }
    }

    #[test]
    fn tries_an_address_without_a_scheme_over_tls_first() {
        let tried: Vec<String> = candidates(" livros.example:8080 ")
            .iter()
            .map(Url::to_string)
            .collect();
        assert_eq!(
            tried,
            [
                "https://livros.example:8080/",
                "http://livros.example:8080/"
            ]
        );
        assert_eq!(candidates("http://livros.example").len(), 1);
    }

    #[test]
    fn opens_nothing_but_the_web() {
        for written in ["", "file:///etc/passwd", "javascript://alert(1)", "http://"] {
            assert_eq!(
                find_server(written),
                Err(Refusal::InvalidAddress),
                "{written}"
            );
        }
    }

    #[test]
    fn remembers_each_server_once() {
        let mut libraries = Libraries::default();
        libraries.open_server(server("https://a.example/", "Itaguaí"));
        libraries.open_server(server("https://b.example/", "Engenho Novo"));
        libraries.open_server(server("https://a.example/", "Casa Verde"));
        assert_eq!(
            libraries.servers,
            [
                server("https://a.example/", "Casa Verde"),
                server("https://b.example/", "Engenho Novo")
            ]
        );
    }

    #[test]
    fn a_forgotten_server_no_longer_opens_by_itself() {
        let mut libraries = Libraries::default();
        let forgotten = server("https://a.example/", "Itaguaí");
        libraries.open_server(forgotten.clone());
        libraries.forget_server(&forgotten.address);
        assert_eq!(libraries, Libraries::default());
    }

    #[test]
    fn keeps_the_list_between_starts() {
        let directory = tempfile::tempdir().unwrap();
        let path = directory.path().join("new/libraries.json");
        assert_eq!(Libraries::read(&path), Libraries::default());
        let mut libraries = Libraries::default();
        libraries.open_server(server("https://a.example/", "Itaguaí"));
        libraries.write(&path).unwrap();
        assert_eq!(Libraries::read(&path), libraries);
        fs::write(&path, "{").unwrap();
        assert_eq!(Libraries::read(&path), Libraries::default());
    }
}
