//! JSON the way the Go relay reads and writes it: strict envelopes (Go `Strict`) and `json.Encoder` bytes.

use serde::de::{self, DeserializeSeed, Deserializer as _, MapAccess, SeqAccess, Visitor};
use serde::{Deserialize, Serialize};
use serde_json::value::RawValue;
use std::collections::{BTreeMap, HashSet};
use std::{fmt, io};

/// Go `json.Encoder` escapes `<`, `>`, `&`, U+2028 and U+2029; serde_json does not.
struct GoFormatter;

impl serde_json::ser::Formatter for GoFormatter {
    fn write_string_fragment<W: ?Sized + io::Write>(&mut self, w: &mut W, fragment: &str) -> io::Result<()> {
        let mut start = 0;
        for (i, c) in fragment.char_indices() {
            let escaped = match c {
                '<' => "\\u003c",
                '>' => "\\u003e",
                '&' => "\\u0026",
                '\u{2028}' => "\\u2028",
                '\u{2029}' => "\\u2029",
                _ => continue,
            };
            w.write_all(fragment[start..i].as_bytes())?;
            w.write_all(escaped.as_bytes())?;
            start = i + c.len_utf8();
        }
        w.write_all(fragment[start..].as_bytes())
    }
}

/// The bytes Go `json.NewEncoder(w).Encode(v)` writes: sorted map keys (serde_json without preserve_order), Go
/// escaping, compact, and a trailing newline. Raw values are written as they are.
pub fn encode<T: Serialize + ?Sized>(value: &T) -> Vec<u8> {
    let mut out = raw(value).get().as_bytes().to_vec();
    out.push(b'\n');
    out
}

/// One value encoded as Go would, kept raw so it can sit inside another encoding unchanged.
pub fn raw<T: Serialize + ?Sized>(value: &T) -> Box<RawValue> {
    let mut out = Vec::new();
    let mut ser = serde_json::Serializer::with_formatter(&mut out, GoFormatter);
    value.serialize(&mut ser).expect("serializing to memory cannot fail");
    RawValue::from_string(String::from_utf8(out).expect("serde_json writes UTF-8")).expect("valid JSON")
}

/// Go re-encodes a `json.RawMessage` (the client's id) compacted and with its escaping; `raw` must be valid JSON.
pub fn compact(raw: &RawValue) -> Box<RawValue> {
    let mut out = String::with_capacity(raw.get().len());
    let (mut string, mut escape) = (false, false);
    for c in raw.get().chars() {
        if !string {
            if !matches!(c, ' ' | '\t' | '\n' | '\r') {
                string = c == '"';
                out.push(c);
            }
            continue;
        }
        if escape {
            escape = false;
        } else if c == '\\' {
            escape = true;
        } else if c == '"' {
            string = false;
        }
        match c {
            '<' => out.push_str("\\u003c"),
            '>' => out.push_str("\\u003e"),
            '&' => out.push_str("\\u0026"),
            '\u{2028}' => out.push_str("\\u2028"),
            '\u{2029}' => out.push_str("\\u2029"),
            _ => out.push(c),
        }
    }
    RawValue::from_string(out).expect("compacting valid JSON keeps it valid")
}

/// A JSON object whose member values stay raw, so values Go encoded keep their bytes (Go structs keep field order).
pub type Object = BTreeMap<String, Box<RawValue>>;

/// A present member stays raw even when it is `null` (Go `json.RawMessage` keeps `null`; `Option` would drop it).
#[derive(Default)]
pub struct Raw<'a>(pub Option<&'a RawValue>);

impl<'de: 'a, 'a> Deserialize<'de> for Raw<'a> {
    fn deserialize<D: serde::Deserializer<'de>>(d: D) -> Result<Self, D::Error> {
        <&'a RawValue>::deserialize(d).map(|r| Raw(Some(r)))
    }
}

/// Go `Strict` with the relay's envelope struct: valid UTF-8, no duplicate member at any depth, no unknown member,
/// nothing after the value. `null` for a string member reads as "" like Go.
pub fn strict<'a, T: Deserialize<'a>>(body: &'a [u8]) -> Option<T> {
    let text = std::str::from_utf8(body).ok()?;
    serde_json::Deserializer::from_str(text).deserialize_any(Unique).ok()?;
    serde_json::from_str(text).ok()
}

/// Walks a document and refuses a repeated object member, as the JCS transform in Go `Strict` does.
struct Unique;

impl<'de> DeserializeSeed<'de> for Unique {
    type Value = ();
    fn deserialize<D: serde::Deserializer<'de>>(self, d: D) -> Result<(), D::Error> {
        d.deserialize_any(self)
    }
}

impl<'de> Visitor<'de> for Unique {
    type Value = ();
    fn expecting(&self, f: &mut fmt::Formatter) -> fmt::Result {
        f.write_str("JSON")
    }
    fn visit_bool<E>(self, _: bool) -> Result<(), E> {
        Ok(())
    }
    fn visit_i64<E>(self, _: i64) -> Result<(), E> {
        Ok(())
    }
    fn visit_u64<E>(self, _: u64) -> Result<(), E> {
        Ok(())
    }
    fn visit_f64<E>(self, _: f64) -> Result<(), E> {
        Ok(())
    }
    fn visit_str<E>(self, _: &str) -> Result<(), E> {
        Ok(())
    }
    fn visit_unit<E>(self) -> Result<(), E> {
        Ok(())
    }
    fn visit_seq<A: SeqAccess<'de>>(self, mut seq: A) -> Result<(), A::Error> {
        while seq.next_element_seed(Unique)?.is_some() {}
        Ok(())
    }
    fn visit_map<A: MapAccess<'de>>(self, mut map: A) -> Result<(), A::Error> {
        let mut seen = HashSet::new();
        while let Some(key) = map.next_key::<String>()? {
            if !seen.insert(key) {
                return Err(de::Error::custom("duplicate member"));
            }
            map.next_value_seed(Unique)?;
        }
        Ok(())
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use serde_json::json;

    #[test]
    fn encode_matches_go_json_encoder() {
        // Bytes from go1.27.1 json.NewEncoder(os.Stdout).Encode of the same map (SAR-MCP-RUST-API-001 spike).
        let v = json!({"z": 1, "m": "한\n\"t\"", "a": {"y": "<b>&\u{2028}", "b": [2, 1]}});
        assert_eq!(
            String::from_utf8(encode(&v)).unwrap(),
            "{\"a\":{\"b\":[2,1],\"y\":\"\\u003cb\\u003e\\u0026\\u2028\"},\"m\":\"한\\n\\\"t\\\"\",\"z\":1}\n"
        );
    }

    #[test]
    fn map_keys_are_sorted() {
        // Fails if any dependency turns on serde_json/preserve_order: every Go map answer would change order.
        let v = json!({"b": 1, "a": {"d": 2, "c": 3}});
        assert_eq!(encode(&v), b"{\"a\":{\"c\":3,\"d\":2},\"b\":1}\n");
    }

    #[test]
    fn raw_members_keep_their_bytes() {
        let mut o = Object::new();
        o.insert("z".into(), RawValue::from_string(r#"{"y":1,"x":2}"#.into()).unwrap());
        o.insert("a".into(), raw("<"));
        assert_eq!(encode(&o), b"{\"a\":\"\\u003c\",\"z\":{\"y\":1,\"x\":2}}\n");
    }

    #[test]
    fn compact_is_go_raw_message() {
        let id = RawValue::from_string(" \"a <b> & c\u{2028}\\\" d\" ".into()).unwrap();
        assert_eq!(compact(&id).get(), "\"a \\u003cb\\u003e \\u0026 c\\u2028\\\" d\"");
        let id = RawValue::from_string("[ 1 , {\"k\" : 1e3} ]".into()).unwrap();
        assert_eq!(compact(&id).get(), "[1,{\"k\":1e3}]");
    }

    #[derive(Deserialize)]
    #[serde(deny_unknown_fields)]
    struct E<'a> {
        #[serde(default)]
        a: Option<String>,
        #[serde(default, borrow)]
        b: Raw<'a>,
    }

    #[test]
    fn strict_refuses_what_go_strict_refuses() {
        assert!(strict::<E>(br#"{"a":"x","b":null}"#).is_some_and(|e| e.b.0.unwrap().get() == "null"));
        assert!(strict::<E>(br#"{"a":null}"#).is_some_and(|e| e.a.is_none() && e.b.0.is_none()));
        for bad in [
            &br#"{"a":"x","c":1}"#[..],         // unknown member
            br#"{"a":"x","a":"y"}"#,            // duplicate
            br#"{"b":{"k":1,"\u006b":2}}"#,     // nested duplicate, escaped key
            br#"{"a":"x"} {}"#,                 // trailing value
            br#"{"a":"\ud800"}"#,               // lone surrogate
            b"{\"a\":\"\xff\"}",                // invalid UTF-8
            br#"{"a":1}"#,                      // wrong type
            b"",
        ] {
            assert!(strict::<E>(bad).is_none(), "{}", String::from_utf8_lossy(bad));
        }
    }
}
