//! Books opened from the file manager, which go into the library on this
//! computer.

use std::{
    error::Error,
    ffi::OsString,
    fmt,
    fs::File,
    io::{self, Read, Seek},
    path::{Path, PathBuf},
};

use serde::{Deserialize, de::DeserializeOwned};
use sha2::{Digest, Sha256};
use tauri::Url;
use ureq::{Body, SendBody, http::Response};

/// What someone asks the app to open, on its command line.
#[derive(Debug, PartialEq)]
pub enum Request {
    Library(Url),
    Books(Vec<PathBuf>),
}

impl Request {
    /// Reads the arguments after the program's name, as relative to `directory`.
    pub fn from_arguments(
        arguments: impl IntoIterator<Item = OsString>,
        directory: &Path,
    ) -> Option<Self> {
        let mut books = Vec::new();
        for argument in arguments {
            match argument.to_str().and_then(|text| Url::parse(text).ok()) {
                Some(address) if matches!(address.scheme(), "http" | "https") => {
                    return Some(Self::Library(address));
                }
                Some(address) if address.scheme() == "file" => {
                    books.extend(address.to_file_path());
                }
                _ => books.push(directory.join(argument)),
            }
        }
        (!books.is_empty()).then_some(Self::Books(books))
    }
}

/// Why a book was not opened, with the file's name.
#[derive(Debug)]
pub enum Refusal {
    Unreadable(String),
    TooLarge(String),
    Unsupported(String),
}

impl Refusal {
    /// The key of the message that explains it, and the file it names.
    pub fn parts(&self) -> (&'static str, &str) {
        match self {
            Self::Unreadable(name) => ("unreadable", name),
            Self::TooLarge(name) => ("too_large", name),
            Self::Unsupported(name) => ("unsupported", name),
        }
    }
}

impl fmt::Display for Refusal {
    fn fmt(&self, formatter: &mut fmt::Formatter) -> fmt::Result {
        let (reason, name) = self.parts();
        write!(formatter, "{name}: {reason}")
    }
}

impl Error for Refusal {}

/// The local library's API, as its one account.
pub struct Shelf {
    agent: ureq::Agent,
    api: Url,
    authorization: String,
}

#[derive(Deserialize)]
struct Session {
    token: String,
}

#[derive(Deserialize)]
struct Document {
    id: String,
}

#[derive(Deserialize)]
struct Documents {
    items: Vec<Document>,
}

impl Shelf {
    pub fn enter(library: &Url, secret: &str) -> Result<Self, Box<dyn Error>> {
        let api = library.join("api/v1/")?;
        let agent: ureq::Agent = ureq::Agent::config_builder()
            .http_status_as_error(false)
            .build()
            .into();
        let response = agent
            .post(api.join("auth/local")?.as_str())
            .header("Content-Type", "application/json")
            .send(serde_json::json!({ "secret": secret }).to_string())?;
        let session: Session = answer(response)?;
        Ok(Self {
            agent,
            api,
            authorization: format!("Bearer {}", session.token),
        })
    }

    /// The id of the document that holds the file, added when the library has
    /// none: opening a book twice never makes two of it.
    pub fn document_for(&self, path: &Path) -> Result<String, Box<dyn Error>> {
        let name = path
            .file_name()
            .unwrap_or(path.as_os_str())
            .to_string_lossy()
            .into_owned();
        let unreadable = |_| Refusal::Unreadable(name.clone());
        let mut file = File::open(path).map_err(unreadable)?;
        let digest = digest_of(&mut file).map_err(unreadable)?;
        match self.find(&digest)? {
            Some(id) => Ok(id),
            None => self.add(file, name),
        }
    }

    fn find(&self, digest: &str) -> Result<Option<String>, Box<dyn Error>> {
        let mut address = self.api.join("documents")?;
        address
            .query_pairs_mut()
            .append_pair("sha256", digest)
            .append_pair("owner", "me")
            .append_pair("limit", "1");
        let response = self
            .agent
            .get(address.as_str())
            .header("Authorization", &self.authorization)
            .call()?;
        let found: Documents = answer(response)?;
        Ok(found.items.into_iter().next().map(|document| document.id))
    }

    fn add(&self, mut file: File, name: String) -> Result<String, Box<dyn Error>> {
        file.rewind()?;
        let boundary = format!("lum-{:032x}", rand_boundary()?);
        let head = format!(
            "--{boundary}\r\nContent-Disposition: form-data; name=\"file\"; filename=\"{}\"\r\nContent-Type: application/octet-stream\r\n\r\n",
            quoted(&name)
        );
        let tail = format!("\r\n--{boundary}--\r\n");
        let mut form = head.as_bytes().chain(file).chain(tail.as_bytes());
        let response = self
            .agent
            .post(self.api.join("documents")?.as_str())
            .header("Authorization", &self.authorization)
            .header(
                "Content-Type",
                &format!("multipart/form-data; boundary={boundary}"),
            )
            .send(SendBody::from_reader(&mut form))?;
        match response.status().as_u16() {
            413 => Err(Refusal::TooLarge(name).into()),
            415 => Err(Refusal::Unsupported(name).into()),
            _ => Ok(answer::<Document>(response)?.id),
        }
    }
}

fn answer<T: DeserializeOwned>(mut response: Response<Body>) -> Result<T, Box<dyn Error>> {
    let status = response.status();
    let body = response.body_mut().read_to_string()?;
    if !status.is_success() {
        return Err(format!("lum answered {status}: {body}").into());
    }
    Ok(serde_json::from_str(&body)?)
}

fn digest_of(file: &mut File) -> io::Result<String> {
    let mut hasher = Sha256::new();
    let mut buffer = vec![0; 64 * 1024];
    loop {
        match file.read(&mut buffer)? {
            0 => break,
            read => hasher.update(&buffer[..read]),
        }
    }
    Ok(hasher
        .finalize()
        .iter()
        .map(|byte| format!("{byte:02x}"))
        .collect())
}

fn rand_boundary() -> Result<u128, getrandom::Error> {
    let mut bytes = [0; 16];
    getrandom::fill(&mut bytes)?;
    Ok(u128::from_ne_bytes(bytes))
}

/// A file name as a quoted string of a header (RFC 2045, section 5.1).
fn quoted(name: &str) -> String {
    name.replace(['\r', '\n'], " ")
        .replace('\\', r"\\")
        .replace('"', r#"\""#)
}

#[cfg(test)]
mod tests {
    use super::*;

    fn request(arguments: &[&str]) -> Option<Request> {
        Request::from_arguments(arguments.iter().map(OsString::from), Path::new("/livros"))
    }

    #[test]
    fn tells_a_library_from_books() {
        assert_eq!(request(&[]), None);
        assert_eq!(
            request(&["https://livros.example"]),
            Some(Request::Library(
                Url::parse("https://livros.example").unwrap()
            ))
        );
        assert_eq!(
            request(&[
                "dom.epub",
                "/tmp/capitu.pdf",
                "file:///tmp/Mem%C3%B3rias.epub"
            ]),
            Some(Request::Books(vec![
                "/livros/dom.epub".into(),
                "/tmp/capitu.pdf".into(),
                "/tmp/Memórias.epub".into()
            ]))
        );
    }

    #[test]
    fn a_name_never_breaks_the_form() {
        assert_eq!(quoted("a\"\r\nb\\.epub"), r#"a\"  b\\.epub"#);
    }
}
