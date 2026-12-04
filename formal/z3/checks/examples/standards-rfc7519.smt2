; expect: sat unsat unsat sat sat sat unsat unsat sat unsat unsat sat sat sat sat unsat unsat sat sat unsat unsat sat unsat sat sat unsat sat unsat unsat unsat sat unsat unsat sat unsat sat sat unsat unsat unsat unsat sat unsat unsat sat sat unsat sat sat unsat sat sat unsat sat unsat unsat sat sat unsat sat unsat sat sat sat unsat sat sat unsat sat sat unsat sat unsat sat sat unsat unsat sat sat sat sat unsat sat sat unsat sat unsat sat sat unsat sat unsat unsat sat sat unsat sat unsat sat sat unsat sat sat unsat unsat unsat sat sat unsat unsat unsat sat unsat unsat unsat sat unsat unsat
; trace:examples RFC7519-STRINGORURI-COMPARE RFC7519-NUMERICDATE-FORMAT RFC7519-CLAIM-UNKNOWN-IGNORE RFC7519-ISS-FORMAT RFC7519-ISS-OPTIONAL RFC7519-SUB-FORMAT RFC7519-SUB-OPTIONAL RFC7519-AUD-FORMAT RFC7519-AUD-SINGLE-STRING RFC7519-AUD-OPTIONAL RFC7519-AUD-INTENDED RFC7519-AUD-REJECT RFC7519-EXP-NUMERICDATE RFC7519-EXP-OPTIONAL RFC7519-EXP-LEEWAY RFC7519-EXP-REJECT RFC7519-NBF-NUMERICDATE RFC7519-NBF-OPTIONAL RFC7519-NBF-LEEWAY RFC7519-NBF-REJECT RFC7519-IAT-NUMERICDATE RFC7519-IAT-OPTIONAL RFC7519-JTI-FORMAT RFC7519-JTI-OPTIONAL RFC7519-TYP-VALUE RFC7519-TYP-UPPERCASE RFC7519-TYP-OPTIONAL RFC7519-CTY-NOT-NESTED RFC7519-CTY-NESTED-PRESENT RFC7519-CTY-NESTED-VALUE RFC7519-CTY-UPPERCASE RFC7519-UNSECURED-CREATE RFC7519-ALG-ACCEPTABLE RFC7519-STRING-COMPARE
; The standard-layer predicates of RFC 7519 on concrete values. Each check-sat
; asserts one predicate on ground values, so sat means the predicate holds and
; unsat means it does not. The expected verdict of each one comes from the
; sentence of RFC 7519 cited above it, not from the predicate.
; Not covered here: whether a value containing ":" is a URI (StringOrURI, §2),
; since RFC7519-STRINGORURI-URI is unformalized and the format predicates take
; any string as a StringOrURI value.
(define-fun ex-empty () JsonObject ((as const JsonObject) Absent))
(define-fun ex-with ((name String) (v JsonValue)) JsonObject
  (store ex-empty name (Present v)))
(define-fun ex-strings2 ((a String) (b String)) JsonValue
  (JStringArray (seq.++ (seq.unit a) (seq.unit b))))
(define-fun ex-strings1 ((a String)) JsonValue
  (JStringArray (seq.unit a)))

; §2 StringOrURI: "StringOrURI values are compared as case-sensitive strings
; with no transformations or canonicalizations applied."
(push 1) (assert (std-stringoruri-equal "https://example.com" "https://example.com")) (check-sat) (pop 1) ; => sat: identical
(push 1) (assert (std-stringoruri-equal "https://Example.com" "https://example.com")) (check-sat) (pop 1) ; => unsat: case differs, though the host is case-insensitive as a URI
(push 1) (assert (std-stringoruri-equal "https://example.com/%7Euser" "https://example.com/~user")) (check-sat) (pop 1) ; => unsat: equal only after URI normalization

; §2 NumericDate: "A JSON numeric value ... other than that non-integer values
; can be represented." A JSON string is not a JSON numeric value.
(push 1) (assert (std-numericdate (JInteger 1300819380))) (check-sat) (pop 1) ; => sat: integer
(push 1) (assert (std-numericdate (JFraction 1300819380.5))) (check-sat) (pop 1) ; => sat: non-integer
(push 1) (assert (std-numericdate (JExponent 1300819380.0))) (check-sat) (pop 1) ; => sat: exponent notation is a JSON number
(push 1) (assert (std-numericdate (JString "1300819380"))) (check-sat) (pop 1) ; => unsat: digits in a string
(push 1) (assert (std-numericdate JNull)) (check-sat) (pop 1) ; => unsat: null

; §4: "in the absence of such requirements, all claims that are not understood
; by implementations MUST be ignored." Arguments: required, understood,
; outcome with the Claim, outcome with it removed. Ignoring a Claim means the
; outcome is the one without it.
(push 1) (assert (std-claim-unknown-ignore false false true true)) (check-sat) (pop 1) ; => sat: ignored
(push 1) (assert (std-claim-unknown-ignore false false false true)) (check-sat) (pop 1) ; => unsat: rejected because of the unknown Claim
(push 1) (assert (std-claim-unknown-ignore false false true false)) (check-sat) (pop 1) ; => unsat: accepted only because of the unknown Claim
(push 1) (assert (std-claim-unknown-ignore true false false true)) (check-sat) (pop 1) ; => sat: the application requires it, outside the Condition
(push 1) (assert (std-claim-unknown-ignore false true false true)) (check-sat) (pop 1) ; => sat: an understood Claim may change the outcome

; §4.1.1: "The "iss" value is a case-sensitive string containing a StringOrURI
; value." §2: "arbitrary string values MAY be used". "Use of this claim is
; OPTIONAL", so the format applies only to a present iss.
(push 1) (assert (std-iss-format (ex-with "iss" (JString "https://example.com")))) (check-sat) (pop 1) ; => sat: URI
(push 1) (assert (std-iss-format (ex-with "iss" (JString "joe")))) (check-sat) (pop 1) ; => sat: arbitrary string without ":"
(push 1) (assert (std-iss-format (ex-with "iss" (JInteger 1)))) (check-sat) (pop 1) ; => unsat: number
(push 1) (assert (std-iss-format (ex-with "iss" (ex-strings1 "https://example.com")))) (check-sat) (pop 1) ; => unsat: array
(push 1) (assert (std-iss-format ex-empty)) (check-sat) (pop 1) ; => sat: omitted
; §4.1.1: "Use of this claim is OPTIONAL." The predicate is the omission the
; clause permits; a present member, even null, is a use of the Claim.
(push 1) (assert (std-iss-omitted ex-empty)) (check-sat) (pop 1) ; => sat: omitted
(push 1) (assert (std-iss-omitted (ex-with "iss" (JString "joe")))) (check-sat) (pop 1) ; => unsat: present
(push 1) (assert (std-iss-omitted (ex-with "iss" JNull))) (check-sat) (pop 1) ; => unsat: present as null

; §4.1.2: "The "sub" value is a case-sensitive string containing a StringOrURI
; value." "Use of this claim is OPTIONAL."
(push 1) (assert (std-sub-format (ex-with "sub" (JString "joe")))) (check-sat) (pop 1) ; => sat: string
(push 1) (assert (std-sub-format (ex-with "sub" (JInteger 42)))) (check-sat) (pop 1) ; => unsat: number
(push 1) (assert (std-sub-format ex-empty)) (check-sat) (pop 1) ; => sat: omitted
(push 1) (assert (std-sub-omitted ex-empty)) (check-sat) (pop 1) ; => sat: omitted
(push 1) (assert (std-sub-omitted (ex-with "sub" (JString "joe")))) (check-sat) (pop 1) ; => unsat: present

; §4.1.3: "In the general case, the "aud" value is an array of case-sensitive
; strings, each containing a StringOrURI value." The single string is the
; special case of the next clause, not this one.
(push 1) (assert (std-aud-format (ex-strings2 "https://a.example" "https://b.example"))) (check-sat) (pop 1) ; => sat: array of strings
(push 1) (assert (std-aud-format (JString "https://a.example"))) (check-sat) (pop 1) ; => unsat: single string
(push 1) (assert (std-aud-format JOtherArray)) (check-sat) (pop 1) ; => unsat: array with a non-string element
(push 1) (assert (std-aud-format (JInteger 1))) (check-sat) (pop 1) ; => unsat: number
; §4.1.3: "In the special case when the JWT has one audience, the "aud" value
; MAY be a single case-sensitive string containing a StringOrURI value."
; The second argument is the Condition: the JWT has one audience.
(push 1) (assert (std-aud-single-string (JString "https://a.example") true)) (check-sat) (pop 1) ; => sat: one audience, string
(push 1) (assert (std-aud-single-string (JString "https://a.example") false)) (check-sat) (pop 1) ; => unsat: several audiences cannot be one string
(push 1) (assert (std-aud-single-string (ex-strings1 "https://a.example") true)) (check-sat) (pop 1) ; => unsat: an array is the general case, not this choice
; §4.1.3: "Use of this claim is OPTIONAL."
(push 1) (assert (std-aud-omitted ex-empty)) (check-sat) (pop 1) ; => sat: omitted
(push 1) (assert (std-aud-omitted (ex-with "aud" (JString "https://a.example")))) (check-sat) (pop 1) ; => unsat: present
; §4.1.3: "Each principal intended to process the JWT MUST identify itself
; with a value in the audience claim. If the principal processing the claim
; does not identify itself with a value in the "aud" claim when this claim is
; present, then the JWT MUST be rejected." The values are case-sensitive
; strings, compared as StringOrURI (§2). The recipient is https://r.example.
(push 1) (assert (std-aud-identifies (ex-with "aud" (JString "https://r.example")) "https://r.example")) (check-sat) (pop 1) ; => sat: the single string is the recipient
(push 1) (assert (std-aud-identifies (ex-with "aud" (ex-strings2 "https://a.example" "https://r.example")) "https://r.example")) (check-sat) (pop 1) ; => sat: one element is the recipient
(push 1) (assert (std-aud-identifies (ex-with "aud" (ex-strings1 "https://a.example")) "https://r.example")) (check-sat) (pop 1) ; => unsat: no element is the recipient
(push 1) (assert (std-aud-identifies (ex-with "aud" (JString "https://R.example")) "https://r.example")) (check-sat) (pop 1) ; => unsat: case differs
(push 1) (assert (std-aud-identifies (ex-with "aud" (ex-strings1 "https://r.example/x")) "https://r.example")) (check-sat) (pop 1) ; => unsat: an element only starting with the recipient
(push 1) (assert (std-aud-identifies (ex-with "aud" (JString "https://a.example https://r.example")) "https://r.example")) (check-sat) (pop 1) ; => unsat: one string containing the recipient is not a value equal to it
(push 1) (assert (std-aud-identifies ex-empty "https://r.example")) (check-sat) (pop 1) ; => sat: absent, outside "when this claim is present"
(push 1) (assert (std-aud-identifies (ex-with "aud" (JInteger 1)) "https://r.example")) (check-sat) (pop 1) ; => unsat: present but no value identifies the recipient
(push 1) (assert (std-aud-identifies (ex-with "aud" JNull) "https://r.example")) (check-sat) (pop 1) ; => unsat: present as null

; §4.1.4: "Its value MUST be a number containing a NumericDate value." "Use of
; this claim is OPTIONAL."
(push 1) (assert (std-exp-numericdate (ex-with "exp" (JInteger 1000)))) (check-sat) (pop 1) ; => sat: integer
(push 1) (assert (std-exp-numericdate (ex-with "exp" (JFraction 1000.5)))) (check-sat) (pop 1) ; => sat: non-integer
(push 1) (assert (std-exp-numericdate (ex-with "exp" (JString "1000")))) (check-sat) (pop 1) ; => unsat: string
(push 1) (assert (std-exp-numericdate ex-empty)) (check-sat) (pop 1) ; => sat: omitted
(push 1) (assert (std-exp-omitted ex-empty)) (check-sat) (pop 1) ; => sat: omitted
(push 1) (assert (std-exp-omitted (ex-with "exp" (JInteger 1000)))) (check-sat) (pop 1) ; => unsat: present
; §4.1.4: "Implementers MAY provide for some small leeway, usually no more
; than a few minutes, to account for clock skew." Providing none is the clause
; not exercised. A negative value would reject before the expiration time; it
; tightens the check rather than allowing for clock skew, so it is no leeway.
; "usually" sets no bound, so no example above a few minutes is given.
(push 1) (assert (std-exp-leeway 0.0)) (check-sat) (pop 1) ; => sat: no leeway
(push 1) (assert (std-exp-leeway 300.0)) (check-sat) (pop 1) ; => sat: a few minutes
(push 1) (assert (std-exp-leeway (- 1.0))) (check-sat) (pop 1) ; => unsat: negative
; §4.1.4: "the expiration time on or after which the JWT MUST NOT be accepted
; for processing. The processing of the "exp" claim requires that the current
; date/time MUST be before the expiration date/time". The leeway relaxes this
; by at most its length (RFC7519-EXP-LEEWAY). The exact instant exp + leeway
; is not fixed by the source and has no example. Arguments: Claims, now, leeway.
(push 1) (assert (std-exp-reject (ex-with "exp" (JInteger 1000)) 999 0.0)) (check-sat) (pop 1) ; => sat: before exp
(push 1) (assert (std-exp-reject (ex-with "exp" (JInteger 1000)) 1000 0.0)) (check-sat) (pop 1) ; => unsat: on exp
(push 1) (assert (std-exp-reject (ex-with "exp" (JInteger 1000)) 1001 0.0)) (check-sat) (pop 1) ; => unsat: after exp
(push 1) (assert (std-exp-reject (ex-with "exp" (JInteger 1000)) 1000 60.0)) (check-sat) (pop 1) ; => sat: on exp, within the leeway
(push 1) (assert (std-exp-reject (ex-with "exp" (JInteger 1000)) 1059 60.0)) (check-sat) (pop 1) ; => sat: within the leeway
(push 1) (assert (std-exp-reject (ex-with "exp" (JInteger 1000)) 1061 60.0)) (check-sat) (pop 1) ; => unsat: beyond the leeway
(push 1) (assert (std-exp-reject (ex-with "exp" (JFraction 1000.5)) 1000 0.0)) (check-sat) (pop 1) ; => sat: before a non-integer exp
(push 1) (assert (std-exp-reject (ex-with "exp" (JFraction 1000.5)) 1001 0.0)) (check-sat) (pop 1) ; => unsat: after a non-integer exp
(push 1) (assert (std-exp-reject ex-empty 5000 0.0)) (check-sat) (pop 1) ; => sat: omitted, the clause does not apply (RFC7519-EXP-OPTIONAL)

; §4.1.5: "Its value MUST be a number containing a NumericDate value." "Use of
; this claim is OPTIONAL."
(push 1) (assert (std-nbf-numericdate (ex-with "nbf" (JInteger 1000)))) (check-sat) (pop 1) ; => sat: integer
(push 1) (assert (std-nbf-numericdate (ex-with "nbf" (JFraction 1000.5)))) (check-sat) (pop 1) ; => sat: non-integer
(push 1) (assert (std-nbf-numericdate (ex-with "nbf" (JString "1000")))) (check-sat) (pop 1) ; => unsat: string
(push 1) (assert (std-nbf-numericdate ex-empty)) (check-sat) (pop 1) ; => sat: omitted
(push 1) (assert (std-nbf-omitted ex-empty)) (check-sat) (pop 1) ; => sat: omitted
(push 1) (assert (std-nbf-omitted (ex-with "nbf" (JInteger 1000)))) (check-sat) (pop 1) ; => unsat: present
; §4.1.5: "Implementers MAY provide for some small leeway, usually no more
; than a few minutes, to account for clock skew." As for exp.
(push 1) (assert (std-nbf-leeway 0.0)) (check-sat) (pop 1) ; => sat: no leeway
(push 1) (assert (std-nbf-leeway 300.0)) (check-sat) (pop 1) ; => sat: a few minutes
(push 1) (assert (std-nbf-leeway (- 1.0))) (check-sat) (pop 1) ; => unsat: negative
; §4.1.5: "the time before which the JWT MUST NOT be accepted for processing.
; The processing of the "nbf" claim requires that the current date/time MUST
; be after or equal to the not-before date/time". The leeway relaxes this by
; at most its length (RFC7519-NBF-LEEWAY); the instant nbf - leeway has no
; example. Arguments: Claims, now, leeway.
(push 1) (assert (std-nbf-reject (ex-with "nbf" (JInteger 1000)) 1000 0.0)) (check-sat) (pop 1) ; => sat: equal to nbf
(push 1) (assert (std-nbf-reject (ex-with "nbf" (JInteger 1000)) 999 0.0)) (check-sat) (pop 1) ; => unsat: before nbf
(push 1) (assert (std-nbf-reject (ex-with "nbf" (JInteger 1000)) 1001 0.0)) (check-sat) (pop 1) ; => sat: after nbf
(push 1) (assert (std-nbf-reject (ex-with "nbf" (JInteger 1000)) 941 60.0)) (check-sat) (pop 1) ; => sat: before nbf, within the leeway
(push 1) (assert (std-nbf-reject (ex-with "nbf" (JInteger 1000)) 939 60.0)) (check-sat) (pop 1) ; => unsat: beyond the leeway
(push 1) (assert (std-nbf-reject (ex-with "nbf" (JFraction 1000.5)) 1000 0.0)) (check-sat) (pop 1) ; => unsat: before a non-integer nbf
(push 1) (assert (std-nbf-reject (ex-with "nbf" (JFraction 1000.5)) 1001 0.0)) (check-sat) (pop 1) ; => sat: after a non-integer nbf
(push 1) (assert (std-nbf-reject ex-empty 0 0.0)) (check-sat) (pop 1) ; => sat: omitted, the clause does not apply (RFC7519-NBF-OPTIONAL)

; §4.1.6: "Its value MUST be a number containing a NumericDate value." "Use of
; this claim is OPTIONAL."
(push 1) (assert (std-iat-numericdate (ex-with "iat" (JInteger 1000)))) (check-sat) (pop 1) ; => sat: integer
(push 1) (assert (std-iat-numericdate (ex-with "iat" (JFraction 1000.5)))) (check-sat) (pop 1) ; => sat: non-integer
(push 1) (assert (std-iat-numericdate (ex-with "iat" (JString "1000")))) (check-sat) (pop 1) ; => unsat: string
(push 1) (assert (std-iat-numericdate ex-empty)) (check-sat) (pop 1) ; => sat: omitted
(push 1) (assert (std-iat-omitted ex-empty)) (check-sat) (pop 1) ; => sat: omitted
(push 1) (assert (std-iat-omitted (ex-with "iat" (JInteger 1000)))) (check-sat) (pop 1) ; => unsat: present

; §4.1.7: "The "jti" value is a case-sensitive string." "Use of this claim is
; OPTIONAL." jti is not a StringOrURI, so ":" places no URI requirement on it.
(push 1) (assert (std-jti-format (ex-with "jti" (JString "id:1 2")))) (check-sat) (pop 1) ; => sat: any string
(push 1) (assert (std-jti-format (ex-with "jti" (JInteger 1)))) (check-sat) (pop 1) ; => unsat: number
(push 1) (assert (std-jti-format ex-empty)) (check-sat) (pop 1) ; => sat: omitted
(push 1) (assert (std-jti-omitted ex-empty)) (check-sat) (pop 1) ; => sat: omitted
(push 1) (assert (std-jti-omitted (ex-with "jti" (JString "id-1")))) (check-sat) (pop 1) ; => unsat: present

; §5.1: "If present, it is RECOMMENDED that its value be "JWT"" and "it is
; RECOMMENDED that "JWT" always be spelled using uppercase characters".
(push 1) (assert (std-jwt-typ-value (ex-with "typ" (JString "JWT")))) (check-sat) (pop 1) ; => sat: JWT
(push 1) (assert (std-jwt-typ-value (ex-with "typ" (JString "jwt")))) (check-sat) (pop 1) ; => unsat: same media type, not uppercase
(push 1) (assert (std-jwt-typ-value (ex-with "typ" (JString "JOSE")))) (check-sat) (pop 1) ; => unsat: another value
(push 1) (assert (std-jwt-typ-value ex-empty)) (check-sat) (pop 1) ; => sat: absent, outside "If present"
; §5.1: "Use of this Header Parameter is OPTIONAL."
(push 1) (assert (std-jwt-typ-omitted ex-empty)) (check-sat) (pop 1) ; => sat: omitted
(push 1) (assert (std-jwt-typ-omitted (ex-with "typ" (JString "JWT")))) (check-sat) (pop 1) ; => unsat: present

; §5.2: "In the normal case in which nested signing or encryption operations
; are not employed, the use of this Header Parameter is NOT RECOMMENDED."
; The second argument is whether nesting is employed.
(push 1) (assert (std-jwt-cty-not-nested ex-empty false)) (check-sat) (pop 1) ; => sat: not nested, no cty
(push 1) (assert (std-jwt-cty-not-nested (ex-with "cty" (JString "JWT")) false)) (check-sat) (pop 1) ; => unsat: not nested, cty used
(push 1) (assert (std-jwt-cty-not-nested (ex-with "cty" (JString "JWT")) true)) (check-sat) (pop 1) ; => sat: nested, outside the Condition
; §5.2: "In the case that nested signing or encryption is employed, this
; Header Parameter MUST be present; in this case, the value MUST be "JWT"".
(push 1) (assert (std-jwt-cty-nested-present (ex-with "cty" (JString "JWT")) true)) (check-sat) (pop 1) ; => sat: nested, present
(push 1) (assert (std-jwt-cty-nested-present ex-empty true)) (check-sat) (pop 1) ; => unsat: nested, absent
(push 1) (assert (std-jwt-cty-nested-present ex-empty false)) (check-sat) (pop 1) ; => sat: not nested, outside the Condition
; The same sentence for the value, with "it is RECOMMENDED that "JWT" always
; be spelled using uppercase characters" (§5.2).
(push 1) (assert (std-jwt-cty-nested-value (ex-with "cty" (JString "JWT")) true)) (check-sat) (pop 1) ; => sat: nested, JWT
(push 1) (assert (std-jwt-cty-nested-value (ex-with "cty" (JString "jwt")) true)) (check-sat) (pop 1) ; => unsat: nested, not uppercase
(push 1) (assert (std-jwt-cty-nested-value (ex-with "cty" (JString "example")) true)) (check-sat) (pop 1) ; => unsat: nested, another value
(push 1) (assert (std-jwt-cty-nested-value ex-empty true)) (check-sat) (pop 1) ; => unsat: nested, absent
(push 1) (assert (std-jwt-cty-nested-value ex-empty false)) (check-sat) (pop 1) ; => sat: not nested, outside the Condition

; §6: "JWTs MAY also be created without a signature or encryption." An
; Unsecured JWT is "a JWS using the "alg" Header Parameter value "none"". The
; value is compared by §7.3, case-sensitively.
(push 1) (assert (std-jwt-unsecured (ex-with "alg" (JString "none")))) (check-sat) (pop 1) ; => sat: none
(push 1) (assert (std-jwt-unsecured (ex-with "alg" (JString "HS256")))) (check-sat) (pop 1) ; => unsat: a secured JWT
(push 1) (assert (std-jwt-unsecured (ex-with "alg" (JString "None")))) (check-sat) (pop 1) ; => unsat: not the value none
(push 1) (assert (std-jwt-unsecured ex-empty)) (check-sat) (pop 1) ; => unsat: no alg

; §7.2: "unless the algorithms used in the JWT are acceptable to the
; application, it SHOULD reject the JWT." The application here accepts RS256
; only; alg values are compared by §7.3.
(define-fun ex-acceptable () (Array String Bool)
  (store ((as const (Array String Bool)) false) "RS256" true))
(push 1) (assert (std-jwt-alg-acceptable (ex-with "alg" (JString "RS256")) ex-acceptable)) (check-sat) (pop 1) ; => sat: acceptable
(push 1) (assert (std-jwt-alg-acceptable (ex-with "alg" (JString "HS256")) ex-acceptable)) (check-sat) (pop 1) ; => unsat: not acceptable
(push 1) (assert (std-jwt-alg-acceptable (ex-with "alg" (JString "rs256")) ex-acceptable)) (check-sat) (pop 1) ; => unsat: case differs
(push 1) (assert (std-jwt-alg-acceptable (ex-with "alg" (JString "none")) ex-acceptable)) (check-sat) (pop 1) ; => unsat: none is not acceptable here

; §7.3: "These comparison rules MUST be used for all JSON string comparisons"
; with the rules of RFC 7159 §8.3: compare "code unit by code unit" after the
; escaping is removed, so the names aud and AUD differ (RFC7519-STRING-COMPARE
; body) and no Unicode normalization applies.
(push 1) (assert (std-jwt-string-equal "aud" "aud")) (check-sat) (pop 1) ; => sat: identical
(push 1) (assert (std-jwt-string-equal "aud" "AUD")) (check-sat) (pop 1) ; => unsat: case differs
(push 1) (assert (std-jwt-string-equal "\u{e9}" "e\u{301}")) (check-sat) (pop 1) ; => unsat: precomposed and decomposed differ in code units
