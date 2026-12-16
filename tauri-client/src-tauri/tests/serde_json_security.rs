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
    // Pins the RUSTSEC-2026-0659 fix: deserializing a bool map key must not
    // consume the first byte of the key string before parsing it. On 1.0.154
    // the map-key bool deserializer used `next_char()` instead of `peek()`,
    // dropping the leading UTF-8 byte (0xC3) of "é" and producing an error
    // message containing invalid UTF-8 (0xA9) instead of the full key "éx".
    // The fixed version reports the complete, valid UTF-8 key in the type error.
    let json = "{\"\u{e9}x\":1}";
    let err = serde_json::from_str::<HashMap<bool, i32>>(json)
        .expect_err("non-boolean map key must be rejected")
        .to_string();
    assert_eq!(
        err, "invalid type: string \"éx\", expected a boolean at line 1 column 6",
        "bool map key error must preserve and report the full UTF-8 key"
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
