//! Regression coverage for the serde_json advisories fixed in 1.0.157:
//! - RUSTSEC-2026-0650: stack overflow parsing nested RawValue (covered by cargo-audit)
//! - RUSTSEC-2026-0649: RawValue from Map must be validated
//! - RUSTSEC-2026-0659: invalid UTF-8 in bool map key error message

use serde::Deserialize;
use serde_json::value::RawValue;
use serde_json::{Map, Value};
use std::collections::HashMap;

#[test]
fn bool_map_key_error_message_is_valid_utf8() {
    let json = "{\"\u{e9}x\":1}";
    let err = serde_json::from_str::<HashMap<bool, i32>>(json)
        .expect_err("non-boolean map key must be rejected")
        .to_string();
    assert!(
        std::str::from_utf8(err.as_bytes()).is_ok(),
        "error message must be valid UTF-8: {:?}",
        err.as_bytes()
    );
}

#[test]
fn raw_value_deserialized_from_untrusted_map_is_rejected() {
    let input = r#"{"$serde_json::private::RawValue":"1,\"role\":\"admin\""}"#;
    let map: Map<String, Value> = serde_json::from_str(input).unwrap();
    assert!(
        <&RawValue>::deserialize(&map).is_err(),
        "RawValue must not accept invalid JSON smuggled through a Map"
    );
}
