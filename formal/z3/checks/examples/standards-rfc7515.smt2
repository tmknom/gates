; expect: unsat unsat sat sat sat sat sat unsat unsat sat sat sat sat sat unsat sat sat unsat unsat sat sat unsat unsat unsat sat sat unsat unsat sat sat unsat sat sat unsat sat unsat sat unsat sat unsat sat unsat sat unsat sat unsat sat unsat sat unsat sat unsat sat sat sat unsat unsat unsat sat unsat sat sat sat sat unsat sat sat unsat unsat sat sat sat unsat sat unsat unsat unsat sat sat sat sat sat unsat unsat unsat sat sat sat sat sat unsat unsat unsat unsat sat sat sat unsat unsat unsat unsat sat unsat sat sat sat unsat unsat sat sat unsat unsat sat sat unsat unsat
; trace:examples RFC7515-HEADER-DEFINED-UNKNOWN-IGNORE RFC7515-HEADER-EXTENSION-UNKNOWN-IGNORE RFC7515-ALG-REQUIRED RFC7515-ALG-UNDERSTAND RFC7515-ALG-FORMAT RFC7515-ALG-APPLICATION-ACCEPTABLE RFC7515-KEY-IDENTIFY RFC7515-JKU-OPTIONAL RFC7515-JWK-OPTIONAL RFC7515-X5U-OPTIONAL RFC7515-X5C-OPTIONAL RFC7515-X5T-OPTIONAL RFC7515-X5T-S256-OPTIONAL RFC7515-KID-FORMAT RFC7515-KID-OPTIONAL RFC7515-TYP-OPTIONAL RFC7515-CTY-OPTIONAL RFC7515-TYP-PREFIX-OMIT RFC7515-CTY-PREFIX-OMIT RFC7515-TYP-PREFIX-RESTORE RFC7515-CTY-PREFIX-RESTORE RFC7515-CRIT-UNDERSTAND RFC7515-CRIT-UNSUPPORTED-INVALID RFC7515-CRIT-FORMAT RFC7515-CRIT-REGISTERED-NAME RFC7515-CRIT-DUPLICATE RFC7515-CRIT-ABSENT-NAME RFC7515-CRIT-EMPTY RFC7515-CRIT-VIOLATION-INVALID RFC7515-CRIT-OPTIONAL RFC7515-STRING-COMPARE
; Examples of the RFC 7515 predicates on concrete JOSE Headers. Each expected
; verdict follows from the cited sentence of RFC 7515: sat where the header
; (and the chosen parameters) satisfy the clause, unsat where they violate it,
; except the crit examples marked "holds" or "fails" (see before
; RFC7515-CRIT-UNDERSTAND).

(define-fun e7515-empty () Header ((as const Header) Absent))
(define-fun e7515-with ((h Header) (n String) (v JsonValue)) Header
  (store h n (Present v)))
(define-fun e7515-alg ((a String)) Header
  (e7515-with e7515-empty "alg" (JString a)))
; alg RS256 and kid, the shape GitHub issues.
(define-fun e7515-base () Header
  (e7515-with (e7515-alg "RS256") "kid" (JString "k1")))
(define-fun e7515-names1 ((a String)) (Seq String) (seq.unit a))
(define-fun e7515-names2 ((a String) (b String)) (Seq String)
  (seq.++ (seq.unit a) (seq.unit b)))
; e7515-base with crit set to the names and, for each name in present, the
; Header Parameter of that name.
(define-fun e7515-crit ((names (Seq String))) Header
  (e7515-with e7515-base "crit" (JStringArray names)))
(define-fun e7515-crit-with ((names (Seq String)) (p String)) Header
  (e7515-with (e7515-crit names) p (JString "v")))
(define-fun e7515-crit-with2 ((names (Seq String)) (p String) (q String)) Header
  (e7515-with (e7515-crit-with names p) q (JString "v")))
(define-fun e7515-set1 ((a String)) (Array String Bool)
  (store ((as const (Array String Bool)) false) a true))

; RFC7515-HEADER-DEFINED-UNKNOWN-IGNORE, §4: "All other Header Parameters
; defined by this specification that are not so designated MUST be ignored
; when not understood." A not-understood x5c or typ must not change the
; outcome; an understood one, and alg and crit (designated MUST be
; understood), and b64 (defined by RFC 7797, not RFC 7515) are outside it.
(push 1) (assert (std-jws-defined-unknown-ignore "x5c" false false true)) (check-sat) (pop 1) ; x5c not understood, rejected only with it: unsat
(push 1) (assert (std-jws-defined-unknown-ignore "typ" false true false)) (check-sat) (pop 1) ; typ not understood, accepted only with it: unsat
(push 1) (assert (std-jws-defined-unknown-ignore "x5c" false true true)) (check-sat) (pop 1) ; x5c not understood, ignored: sat
(push 1) (assert (std-jws-defined-unknown-ignore "x5c" true false true)) (check-sat) (pop 1) ; x5c understood: sat
(push 1) (assert (std-jws-defined-unknown-ignore "alg" false false true)) (check-sat) (pop 1) ; alg is designated: sat
(push 1) (assert (std-jws-defined-unknown-ignore "crit" false false true)) (check-sat) (pop 1) ; crit is designated: sat
(push 1) (assert (std-jws-defined-unknown-ignore "b64" false false true)) (check-sat) (pop 1) ; b64 not defined by RFC 7515: sat

; RFC7515-HEADER-EXTENSION-UNKNOWN-IGNORE, §4: "Unless listed as a critical
; Header Parameter, per Section 4.1.11, all Header Parameters not defined by
; this specification MUST be ignored when not understood." b64 is defined by
; RFC 7797, so it is "not defined by this specification".
(push 1) (assert (std-jws-extension-unknown-ignore "exp" false false false true)) (check-sat) (pop 1) ; exp not listed, not understood, not ignored: unsat
(push 1) (assert (std-jws-extension-unknown-ignore "b64" false false false true)) (check-sat) (pop 1) ; b64 not listed, not understood, not ignored: unsat
(push 1) (assert (std-jws-extension-unknown-ignore "exp" false false true true)) (check-sat) (pop 1) ; exp ignored: sat
(push 1) (assert (std-jws-extension-unknown-ignore "exp" true false false true)) (check-sat) (pop 1) ; exp listed in crit: sat
(push 1) (assert (std-jws-extension-unknown-ignore "exp" false true false true)) (check-sat) (pop 1) ; exp understood: sat
(push 1) (assert (std-jws-extension-unknown-ignore "kid" false false false true)) (check-sat) (pop 1) ; kid defined by RFC 7515: sat

; RFC7515-ALG-REQUIRED, §4.1.1: "This Header Parameter MUST be present". The
; clause asks for the member; its value is RFC7515-ALG-FORMAT's.
(push 1) (assert (std-jws-alg-present e7515-base)) (check-sat) (pop 1) ; alg present: sat
(push 1) (assert (std-jws-alg-present (e7515-with e7515-empty "kid" (JString "k1")))) (check-sat) (pop 1) ; alg missing: unsat
(push 1) (assert (std-jws-alg-present (e7515-with e7515-empty "alg" JNull))) (check-sat) (pop 1) ; alg null is present: sat

; RFC7515-ALG-UNDERSTAND, §4.1.1: "MUST be understood and processed by
; implementations". With RS256 implemented, an alg the implementation does not
; implement cannot be understood; "rs256" is another value, since the alg value
; is "a case-sensitive ASCII string".
(push 1) (assert (std-jws-alg-understood (e7515-alg "RS256") (e7515-set1 "RS256"))) (check-sat) (pop 1) ; RS256 implemented: sat
(push 1) (assert (std-jws-alg-understood (e7515-alg "HS256") (e7515-set1 "RS256"))) (check-sat) (pop 1) ; HS256 not implemented: unsat
(push 1) (assert (std-jws-alg-understood (e7515-alg "rs256") (e7515-set1 "RS256"))) (check-sat) (pop 1) ; rs256 differs in case: unsat

; RFC7515-ALG-FORMAT, §4.1.1: "The "alg" value is a case-sensitive ASCII string
; containing a StringOrURI value." A StringOrURI may be a URI. Without alg there
; is no value to constrain; presence is RFC7515-ALG-REQUIRED.
(push 1) (assert (std-jws-alg-format (e7515-alg "RS256"))) (check-sat) (pop 1) ; RS256: sat
(push 1) (assert (std-jws-alg-format (e7515-alg "urn:example:alg"))) (check-sat) (pop 1) ; a URI: sat
(push 1) (assert (std-jws-alg-format (e7515-with e7515-empty "alg" (JInteger 256)))) (check-sat) (pop 1) ; a number: unsat
(push 1) (assert (std-jws-alg-format (e7515-with e7515-empty "alg" JNull))) (check-sat) (pop 1) ; null: unsat
(push 1) (assert (std-jws-alg-format (e7515-alg "RS256\u{e9}"))) (check-sat) (pop 1) ; non-ASCII: unsat
(push 1) (assert (std-jws-alg-format e7515-empty)) (check-sat) (pop 1) ; no alg: sat

; RFC7515-ALG-APPLICATION-ACCEPTABLE, §5.2: "unless the algorithm(s) used in
; the JWS are acceptable to the application, it SHOULD consider the JWS to be
; invalid." The application accepts only RS256 here.
(push 1) (assert (std-jws-alg-application-acceptable (e7515-alg "RS256") (e7515-set1 "RS256"))) (check-sat) (pop 1) ; RS256: sat
(push 1) (assert (std-jws-alg-application-acceptable (e7515-alg "none") (e7515-set1 "RS256"))) (check-sat) (pop 1) ; none: unsat
(push 1) (assert (std-jws-alg-application-acceptable (e7515-alg "PS256") (e7515-set1 "RS256"))) (check-sat) (pop 1) ; PS256: unsat

; RFC7515-KEY-IDENTIFY, §6: "The producer SHOULD include sufficient information
; in the Header Parameters to identify the key used, unless the application
; uses another means or convention to determine the key used." §6 lists jku,
; jwk, kid, x5u, x5c, x5t and x5t#S256 as the means in the header.
(push 1) (assert (std-jws-key-identify e7515-base false)) (check-sat) (pop 1) ; kid: sat
(push 1) (assert (std-jws-key-identify (e7515-with (e7515-alg "RS256") "x5t#S256" (JString "t")) false)) (check-sat) (pop 1) ; x5t#S256: sat
(push 1) (assert (std-jws-key-identify (e7515-with (e7515-alg "RS256") "typ" (JString "JWT")) false)) (check-sat) (pop 1) ; no key parameter: unsat
(push 1) (assert (std-jws-key-identify (e7515-alg "RS256") true)) (check-sat) (pop 1) ; key determined by another means: sat

; RFC7515-JKU-OPTIONAL, RFC7515-JWK-OPTIONAL, RFC7515-X5U-OPTIONAL,
; RFC7515-X5C-OPTIONAL, RFC7515-X5T-OPTIONAL, RFC7515-X5T-S256-OPTIONAL,
; RFC7515-KID-OPTIONAL, RFC7515-TYP-OPTIONAL, RFC7515-CTY-OPTIONAL and
; RFC7515-CRIT-OPTIONAL, §4.1.2-§4.1.11: "Use of this Header Parameter is
; OPTIONAL." The predicate is the choice the clause permits, omitting the
; parameter: a header without it makes that choice, a header with it does not.
(push 1) (assert (std-jws-jku-omitted e7515-base)) (check-sat) (pop 1) ; no jku: sat
(push 1) (assert (std-jws-jku-omitted (e7515-with e7515-base "jku" (JString "https://example.com/jwks")))) (check-sat) (pop 1) ; jku: unsat
(push 1) (assert (std-jws-jwk-omitted e7515-base)) (check-sat) (pop 1) ; no jwk: sat
(push 1) (assert (std-jws-jwk-omitted (e7515-with e7515-base "jwk" JObject))) (check-sat) (pop 1) ; jwk: unsat
(push 1) (assert (std-jws-x5u-omitted e7515-base)) (check-sat) (pop 1) ; no x5u: sat
(push 1) (assert (std-jws-x5u-omitted (e7515-with e7515-base "x5u" (JString "https://example.com/cert")))) (check-sat) (pop 1) ; x5u: unsat
(push 1) (assert (std-jws-x5c-omitted e7515-base)) (check-sat) (pop 1) ; no x5c: sat
(push 1) (assert (std-jws-x5c-omitted (e7515-with e7515-base "x5c" (JStringArray (e7515-names1 "MIIC"))))) (check-sat) (pop 1) ; x5c: unsat
(push 1) (assert (std-jws-x5t-omitted e7515-base)) (check-sat) (pop 1) ; no x5t: sat
(push 1) (assert (std-jws-x5t-omitted (e7515-with e7515-base "x5t" (JString "t")))) (check-sat) (pop 1) ; x5t: unsat
(push 1) (assert (std-jws-x5t-s256-omitted e7515-base)) (check-sat) (pop 1) ; no x5t#S256: sat
(push 1) (assert (std-jws-x5t-s256-omitted (e7515-with e7515-base "x5t#S256" (JString "t")))) (check-sat) (pop 1) ; x5t#S256: unsat
(push 1) (assert (std-jws-kid-omitted (e7515-alg "RS256"))) (check-sat) (pop 1) ; no kid: sat
(push 1) (assert (std-jws-kid-omitted e7515-base)) (check-sat) (pop 1) ; kid: unsat
(push 1) (assert (std-jws-typ-omitted e7515-base)) (check-sat) (pop 1) ; no typ: sat
(push 1) (assert (std-jws-typ-omitted (e7515-with e7515-base "typ" (JString "JWT")))) (check-sat) (pop 1) ; typ: unsat
(push 1) (assert (std-jws-cty-omitted e7515-base)) (check-sat) (pop 1) ; no cty: sat
(push 1) (assert (std-jws-cty-omitted (e7515-with e7515-base "cty" (JString "JWT")))) (check-sat) (pop 1) ; cty: unsat
(push 1) (assert (std-jws-crit-omitted e7515-base)) (check-sat) (pop 1) ; no crit: sat
(push 1) (assert (std-jws-crit-omitted (e7515-crit-with (e7515-names1 "exp") "exp"))) (check-sat) (pop 1) ; crit: unsat

; RFC7515-KID-FORMAT, §4.1.4: "Its value MUST be a case-sensitive string." The
; empty string is a string; the clause sets no minimum length. Without kid
; there is no value (RFC7515-KID-OPTIONAL).
(push 1) (assert (std-jws-kid-format e7515-base)) (check-sat) (pop 1) ; kid string: sat
(push 1) (assert (std-jws-kid-format (e7515-with e7515-base "kid" (JString "")))) (check-sat) (pop 1) ; kid empty string: sat
(push 1) (assert (std-jws-kid-format (e7515-alg "RS256"))) (check-sat) (pop 1) ; no kid: sat
(push 1) (assert (std-jws-kid-format (e7515-with e7515-base "kid" (JInteger 1)))) (check-sat) (pop 1) ; kid number: unsat
(push 1) (assert (std-jws-kid-format (e7515-with e7515-base "kid" JNull))) (check-sat) (pop 1) ; kid null: unsat
(push 1) (assert (std-jws-kid-format (e7515-with e7515-base "kid" (JStringArray (e7515-names1 "k1"))))) (check-sat) (pop 1) ; kid array: unsat

; RFC7515-TYP-PREFIX-OMIT, §4.1.9: "it is RECOMMENDED that producers omit an
; "application/" prefix of a media type value in a "typ" Header Parameter when
; no other '/' appears in the media type value." The same section: the media
; type "application/example;part="1/2"" cannot be shortened. A prefix in
; another case is in standards-rfc7515-media-type-case.smt2.
(push 1) (assert (std-jws-typ-prefix-omitted (e7515-with e7515-base "typ" (JString "example")))) (check-sat) (pop 1) ; example: sat
(push 1) (assert (std-jws-typ-prefix-omitted (e7515-with e7515-base "typ" (JString "application/example")))) (check-sat) (pop 1) ; application/example: unsat
(push 1) (assert (std-jws-typ-prefix-omitted (e7515-with e7515-base "typ" (JString "application/example;part=""1/2""")))) (check-sat) (pop 1) ; another '/': sat
(push 1) (assert (std-jws-typ-prefix-omitted (e7515-with e7515-base "typ" (JString "text/plain")))) (check-sat) (pop 1) ; no application/ prefix: sat
(push 1) (assert (std-jws-typ-prefix-omitted e7515-base)) (check-sat) (pop 1) ; no typ: sat

; RFC7515-CTY-PREFIX-OMIT, §4.1.10: the same sentence for "cty".
(push 1) (assert (std-jws-cty-prefix-omitted (e7515-with e7515-base "cty" (JString "JWT")))) (check-sat) (pop 1) ; JWT: sat
(push 1) (assert (std-jws-cty-prefix-omitted (e7515-with e7515-base "cty" (JString "application/JWT")))) (check-sat) (pop 1) ; application/JWT: unsat
(push 1) (assert (std-jws-cty-prefix-omitted (e7515-with e7515-base "cty" (JString "application/example;part=""1/2""")))) (check-sat) (pop 1) ; another '/': sat

; RFC7515-TYP-PREFIX-RESTORE, §4.1.9: "A recipient using the media type value
; MUST treat it as if "application/" were prepended to any "typ" value not
; containing a '/'." A media type in another case is in
; standards-rfc7515-media-type-case.smt2.
(push 1) (assert (std-jws-typ-prefix-restore (e7515-with e7515-base "typ" (JString "example")) true "application/example")) (check-sat) (pop 1) ; restored: sat
(push 1) (assert (std-jws-typ-prefix-restore (e7515-with e7515-base "typ" (JString "example")) true "example")) (check-sat) (pop 1) ; taken as is: unsat
(push 1) (assert (std-jws-typ-prefix-restore (e7515-with e7515-base "typ" (JString "example")) true "text/example")) (check-sat) (pop 1) ; another type: unsat
(push 1) (assert (std-jws-typ-prefix-restore (e7515-with e7515-base "typ" (JString "example")) false "example")) (check-sat) (pop 1) ; value not used: sat
(push 1) (assert (std-jws-typ-prefix-restore (e7515-with e7515-base "typ" (JString "application/example")) true "application/example")) (check-sat) (pop 1) ; contains '/': sat

; RFC7515-CTY-PREFIX-RESTORE, §4.1.10: the same sentence for "cty".
(push 1) (assert (std-jws-cty-prefix-restore (e7515-with e7515-base "cty" (JString "JWT")) true "application/JWT")) (check-sat) (pop 1) ; restored: sat
(push 1) (assert (std-jws-cty-prefix-restore (e7515-with e7515-base "cty" (JString "JWT")) true "JWT")) (check-sat) (pop 1) ; taken as is: unsat
(push 1) (assert (std-jws-cty-prefix-restore (e7515-with e7515-base "cty" (JString "example;part=""1/2""")) true "example;part=""1/2""")) (check-sat) (pop 1) ; contains '/': sat

; The crit predicates quantify over the positions of the crit list. On a list
; of strings, Z3 4.13 returns unknown for most of them (its sequence theory is
; incomplete for sequences of strings), so the examples below whose verdict
; needs a name in the list give the list as e7515-s, fixed by its length and
; its names, and ask only for refutations: where the clause holds, the negation
; of the predicate is asserted ("holds: unsat"); where it fails, the predicate
; is asserted ("fails: unsat"). The other examples assert the predicate.
(declare-const e7515-s (Seq String))
(define-fun e7515-list1 ((a String)) Bool
  (and (= (seq.len e7515-s) 1) (= (seq.nth e7515-s 0) a)))
(define-fun e7515-list2 ((a String) (b String)) Bool
  (and (= (seq.len e7515-s) 2) (= (seq.nth e7515-s 1) b) (= (seq.nth e7515-s 0) a)))
(define-fun e7515-crit-s () Header
  (e7515-with e7515-base "crit" (JStringArray e7515-s)))
(define-fun e7515-crit-s-with ((p String)) Header
  (e7515-with e7515-crit-s p (JString "v")))

; RFC7515-CRIT-UNDERSTAND and RFC7515-CRIT-UNSUPPORTED-INVALID, §4.1.11: "If
; any of the listed extension Header Parameters are not understood and
; supported by the recipient, then the JWS is invalid." The recipient
; understands only exp here. An empty list lists nothing.
(push 1) (assert (e7515-list1 "exp")) (assert (not (std-jws-crit-understood (e7515-crit-s-with "exp") (e7515-set1 "exp")))) (check-sat) (pop 1) ; [exp] understood, holds: unsat
(push 1) (assert (e7515-list2 "exp" "b64")) (assert (std-jws-crit-understood (e7515-with (e7515-crit-s-with "exp") "b64" (JString "v")) (e7515-set1 "exp"))) (check-sat) (pop 1) ; [exp, b64], b64 not understood, fails: unsat
(push 1) (assert (e7515-list1 "foo")) (assert (std-jws-crit-understood (e7515-crit-s-with "foo") (e7515-set1 "exp"))) (check-sat) (pop 1) ; [foo] not understood, fails: unsat
(push 1) (assert (std-jws-crit-understood e7515-base (e7515-set1 "exp"))) (check-sat) (pop 1) ; no crit: sat
(push 1) (assert (std-jws-crit-understood (e7515-crit (as seq.empty (Seq String))) (e7515-set1 "exp"))) (check-sat) (pop 1) ; empty crit lists nothing: sat

; RFC7515-CRIT-FORMAT, §4.1.11: "Its value is an array listing the Header
; Parameter names". An empty array is an array; emptiness is RFC7515-CRIT-EMPTY.
(push 1) (assert (std-jws-crit-format (e7515-crit-with (e7515-names1 "exp") "exp"))) (check-sat) (pop 1) ; array of names: sat
(push 1) (assert (std-jws-crit-format (e7515-crit (as seq.empty (Seq String))))) (check-sat) (pop 1) ; empty array: sat
(push 1) (assert (std-jws-crit-format e7515-base)) (check-sat) (pop 1) ; no crit: sat
(push 1) (assert (std-jws-crit-format (e7515-with e7515-base "crit" (JString "exp")))) (check-sat) (pop 1) ; a string: unsat
(push 1) (assert (std-jws-crit-format (e7515-with e7515-base "crit" JOtherArray))) (check-sat) (pop 1) ; array with a non-string: unsat
(push 1) (assert (std-jws-crit-format (e7515-with e7515-base "crit" JNull))) (check-sat) (pop 1) ; null: unsat

; RFC7515-CRIT-REGISTERED-NAME, §4.1.11: "Producers MUST NOT include Header
; Parameter names defined by this specification or [JWA] for use with JWS ...
; in the "crit" list." RFC 7518 defines Header Parameters only for JWE (epk,
; §4.6.1). b64 is defined by RFC 7797, which asks to list it (RFC 7797 §6).
; Names compare case-sensitively (§5.3), so "ALG" is not "alg".
(push 1) (assert (std-jws-crit-registered-name (e7515-crit-with (e7515-names1 "exp") "exp"))) (check-sat) (pop 1) ; exp: sat
(push 1) (assert (std-jws-crit-registered-name (e7515-crit-with (e7515-names1 "b64") "b64"))) (check-sat) (pop 1) ; b64: sat
(push 1) (assert (std-jws-crit-registered-name (e7515-crit-with (e7515-names1 "epk") "epk"))) (check-sat) (pop 1) ; epk, JWE only: sat
(push 1) (assert (std-jws-crit-registered-name (e7515-crit-with (e7515-names1 "ALG") "ALG"))) (check-sat) (pop 1) ; ALG: sat
(push 1) (assert (std-jws-crit-registered-name e7515-base)) (check-sat) (pop 1) ; no crit: sat
(push 1) (assert (e7515-list1 "alg")) (assert (std-jws-crit-registered-name e7515-crit-s)) (check-sat) (pop 1) ; [alg], fails: unsat
(push 1) (assert (e7515-list1 "kid")) (assert (std-jws-crit-registered-name e7515-crit-s)) (check-sat) (pop 1) ; [kid], fails: unsat
(push 1) (assert (e7515-list1 "x5t#S256")) (assert (std-jws-crit-registered-name (e7515-crit-s-with "x5t#S256"))) (check-sat) (pop 1) ; [x5t#S256], fails: unsat
(push 1) (assert (e7515-list2 "exp" "typ")) (assert (std-jws-crit-registered-name (e7515-with (e7515-crit-s-with "exp") "typ" (JString "JWT")))) (check-sat) (pop 1) ; [exp, typ], fails: unsat

; RFC7515-CRIT-DUPLICATE, §4.1.11: "Producers MUST NOT include ... duplicate
; names ... in the "crit" list." Names compare case-sensitively (§5.3). A list
; that repeats a name (["exp", "exp"]) violates the clause, but Z3 4.13 returns
; unknown for the predicate on it in every form tried (the list as a literal,
; or fixed by its length and names, with the predicate or its negation), so the
; examples here are only lists without a duplicate.
(push 1) (assert (std-jws-crit-duplicate (e7515-crit-with2 (e7515-names2 "exp" "b64") "exp" "b64"))) (check-sat) (pop 1) ; distinct: sat
(push 1) (assert (std-jws-crit-duplicate (e7515-crit-with2 (e7515-names2 "exp" "EXP") "exp" "EXP"))) (check-sat) (pop 1) ; exp and EXP: sat
(push 1) (assert (std-jws-crit-duplicate e7515-base)) (check-sat) (pop 1) ; no crit: sat

; RFC7515-CRIT-ABSENT-NAME, §4.1.11: "Producers MUST NOT include ... names that
; do not occur as Header Parameter names within the JOSE Header in the "crit"
; list." A member whose value is null still occurs as a name.
(push 1) (assert (e7515-list1 "exp")) (assert (not (std-jws-crit-absent-name (e7515-crit-s-with "exp")))) (check-sat) (pop 1) ; [exp] with exp, holds: unsat
(push 1) (assert (e7515-list1 "exp")) (assert (not (std-jws-crit-absent-name (e7515-with e7515-crit-s "exp" JNull)))) (check-sat) (pop 1) ; [exp] with exp null, holds: unsat
(push 1) (assert (e7515-list1 "exp")) (assert (std-jws-crit-absent-name e7515-crit-s)) (check-sat) (pop 1) ; [exp] without exp, fails: unsat
(push 1) (assert (e7515-list2 "b64" "exp")) (assert (std-jws-crit-absent-name (e7515-crit-s-with "b64"))) (check-sat) (pop 1) ; [b64, exp] without exp, fails: unsat
(push 1) (assert (std-jws-crit-absent-name e7515-base)) (check-sat) (pop 1) ; no crit: sat

; RFC7515-CRIT-EMPTY, §4.1.11: "Producers MUST NOT use the empty list "[]" as
; the "crit" value."
(push 1) (assert (std-jws-crit-empty (e7515-crit (as seq.empty (Seq String))))) (check-sat) (pop 1) ; []: unsat
(push 1) (assert (std-jws-crit-empty (e7515-crit-with (e7515-names1 "exp") "exp"))) (check-sat) (pop 1) ; [exp]: sat
(push 1) (assert (std-jws-crit-empty e7515-base)) (check-sat) (pop 1) ; no crit: sat

; RFC7515-CRIT-VIOLATION-INVALID, §4.1.11: "Recipients MAY consider the JWS to
; be invalid if the critical list contains any Header Parameter names defined by
; this specification or [JWA] for use with JWS or if any other constraints on
; its use are violated." The predicate is the recipient's choice to treat the
; JWS as invalid under this permission; not choosing it always holds. The
; permission does not reach a crit that meets every constraint, nor a header
; without crit. A duplicate name is left out for the reason given at
; RFC7515-CRIT-DUPLICATE.
(push 1) (assert (std-jws-crit-violation-invalid (e7515-crit-with (e7515-names1 "exp") "exp") false)) (check-sat) (pop 1) ; not chosen: sat
(push 1) (assert (e7515-list1 "alg")) (assert (not (std-jws-crit-violation-invalid e7515-crit-s true))) (check-sat) (pop 1) ; [alg], holds: unsat
(push 1) (assert (e7515-list1 "exp")) (assert (not (std-jws-crit-violation-invalid e7515-crit-s true))) (check-sat) (pop 1) ; [exp] without exp, holds: unsat
(push 1) (assert (std-jws-crit-violation-invalid (e7515-crit (as seq.empty (Seq String))) true)) (check-sat) (pop 1) ; empty: sat
(push 1) (assert (std-jws-crit-violation-invalid (e7515-with e7515-base "crit" (JString "exp")) true)) (check-sat) (pop 1) ; not an array: sat
(push 1) (assert (e7515-list1 "exp")) (assert (std-jws-crit-violation-invalid (e7515-crit-s-with "exp") true)) (check-sat) (pop 1) ; [exp] with exp meets every constraint, fails: unsat
(push 1) (assert (std-jws-crit-violation-invalid e7515-base true)) (check-sat) (pop 1) ; no crit: unsat

; RFC7515-STRING-COMPARE, §5.3 and §10.13: the JSON string "sig" equals the one
; with s written as an escape, and "SIG" and "Sig" equal neither. Model strings
; are taken after the escapes are removed.
(push 1) (assert (std-jws-string-equal "sig" "sig")) (check-sat) (pop 1) ; same: sat
(push 1) (assert (std-jws-string-equal "\u{73}ig" "sig")) (check-sat) (pop 1) ; escaped s: sat
(push 1) (assert (std-jws-string-equal "SIG" "sig")) (check-sat) (pop 1) ; SIG: unsat
(push 1) (assert (std-jws-string-equal "Sig" "sig")) (check-sat) (pop 1) ; Sig: unsat
