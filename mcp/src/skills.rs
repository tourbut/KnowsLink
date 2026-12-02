//! The MCP Skills extension (SEP-2640, io.modelcontextprotocol/skills, beta) for 2026-07-28 clients that declare it:
//! one fixed skill built into the binary from skills/knowslink/SKILL.md. Nothing here reads user input into content.

use serde_json::{Map, Value, json};
use sha2::{Digest, Sha256};

pub const EXTENSION: &str = "io.modelcontextprotocol/skills";
/// Methods a declaring client may call; for anyone else they stay "Method not found".
pub const METHODS: [&str; 5] = ["skills/list", "skills/get", "resources/read", "resources/list", "resources/templates/list"];

const URI: &str = "skill://knowslink/SKILL.md";
const SKILL_MD: &str = include_str!("../skills/knowslink/SKILL.md");

/// The SKILL.md frontmatter as a JSON object. shortcut: reads only one-line `key: value` plain scalars (the test keeps
/// the file to that form); a nested or quoted field needs a YAML parser.
fn frontmatter() -> Value {
    let body = SKILL_MD.strip_prefix("---\n").expect("SKILL.md starts with frontmatter");
    let (head, _) = body.split_once("\n---\n").expect("SKILL.md frontmatter ends");
    let fields: Map<String, Value> = head
        .lines()
        .map(|l| l.split_once(": ").expect("key: value"))
        .map(|(k, v)| (k.to_string(), Value::String(v.to_string())))
        .collect();
    Value::Object(fields)
}

fn entry() -> Value {
    let digest: String = Sha256::digest(SKILL_MD.as_bytes()).iter().map(|b| format!("{b:02x}")).collect();
    json!({
        "uri": URI,
        "frontmatter": frontmatter(),
        "resources": [{"uri": URI, "digest": format!("sha256:{digest}"), "size": SKILL_MD.len()}],
    })
}

pub fn list() -> Value {
    json!({"skills": [entry()]})
}

pub fn get(uri: &str) -> Option<Value> {
    (uri == URI).then(|| json!({"skill": entry()}))
}

pub fn read(uri: &str) -> Option<Value> {
    (uri == URI).then(|| json!({"contents": [{"uri": URI, "mimeType": "text/markdown", "text": SKILL_MD}]}))
}

/// The base protocol's answer for an unknown resource, which skills/get shares (-32602).
pub fn not_found(uri: &str) -> Value {
    json!({"code": rmcp::model::ErrorCode::INVALID_PARAMS.0, "message": "Resource not found", "data": {"uri": uri}})
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn skill_is_well_formed() {
        let f = frontmatter();
        // Agent Skills naming: lowercase letters, digits and hyphens, at most 64; it must equal the URI's skill path.
        let name = f["name"].as_str().unwrap();
        assert!(name.len() <= 64 && name.bytes().all(|b| b.is_ascii_lowercase() || b.is_ascii_digit() || b == b'-'));
        assert_eq!(URI, format!("skill://{name}/SKILL.md"));
        assert!(!f["description"].as_str().unwrap().is_empty() && f.as_object().unwrap().len() == 2);
        for v in f.as_object().unwrap().values() {
            let v = v.as_str().unwrap();
            // Plain YAML scalars only, so the JSON above equals what a YAML parser reads.
            assert!(!v.contains(": ") && !v.contains(" #") && !v.starts_with(['"', '\'', '[', '{', '>', '|', '&', '*', '!']), "{v}");
        }
        // Fixed server content: no links, addresses or IDs (handover rule).
        for banned in ["http", "://", "@", "agent_"] {
            assert!(!SKILL_MD.contains(banned), "{banned}");
        }
        assert!(SKILL_MD.len() < 16 << 10 && !SKILL_MD.contains('\r'));
    }

    #[test]
    fn manifest_matches_served_bytes() {
        let e = &list()["skills"][0];
        assert_eq!(e, &get(URI).unwrap()["skill"]);
        let text = read(URI).unwrap()["contents"][0]["text"].as_str().unwrap().to_string();
        let file = &e["resources"][0];
        assert_eq!(file["size"], text.len());
        let hex: String = Sha256::digest(text.as_bytes()).iter().map(|b| format!("{b:02x}")).collect();
        assert_eq!(file["digest"], format!("sha256:{hex}"));
        assert!(get("skill://knowslink/other.md").is_none() && read("skill://KNOWSLINK/SKILL.md").is_none());
    }
}
