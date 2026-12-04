; expect: sat unsat sat sat sat unsat unsat unsat unsat sat sat sat unsat sat sat unsat sat sat sat unsat sat sat sat unsat sat sat sat unsat unsat unsat sat sat unsat unsat unsat sat unsat unsat sat sat sat unsat unsat unsat sat unsat sat sat unsat unsat sat unsat sat sat sat sat sat sat unsat sat sat unsat sat sat sat unsat sat sat unsat sat sat sat unsat sat sat sat unsat unsat unsat sat unsat unsat sat sat sat unsat unsat sat sat sat unsat sat sat sat unsat unsat sat unsat unsat sat unsat unsat sat unsat sat sat sat unsat sat sat sat unsat sat sat sat unsat unsat unsat unsat sat sat unsat unsat unsat sat sat sat unsat unsat sat sat unsat unsat unsat sat unsat sat sat sat unsat sat sat sat unsat sat sat sat unsat sat sat sat unsat unsat sat sat unsat unsat sat sat unsat unsat unsat
; trace:examples OIDCC-ISS-REQUIRED OIDCC-ISS-FORMAT OIDCC-SUB-REQUIRED OIDCC-SUB-LENGTH OIDCC-SUB-FORMAT OIDCC-AUD-REQUIRED OIDCC-AUD-CLIENT-ID OIDCC-AUD-OTHER OIDCC-AUD-FORMAT OIDCC-AUD-SINGLE-STRING OIDCC-EXP-REQUIRED OIDCC-EXP-REJECT OIDCC-EXP-LEEWAY OIDCC-EXP-FORMAT OIDCC-IAT-REQUIRED OIDCC-IAT-FORMAT OIDCC-AUTH-TIME-REQUIRED OIDCC-AUTH-TIME-OPTIONAL OIDCC-NONCE-VERIFY OIDCC-NONCE-INCLUDE OIDCC-NONCE-FORMAT OIDCC-ACR-OPTIONAL OIDCC-AMR-OPTIONAL OIDCC-AZP-OPTIONAL OIDCC-AZP-CLIENT-ID OIDCC-CLAIM-UNKNOWN-IGNORE OIDCC-ALG-NONE OIDCC-KEY-HEADER-AVOID OIDCC-CODE-ISS-MATCH OIDCC-CODE-AUD-CLIENT OIDCC-CODE-AUD-MULTIPLE OIDCC-CODE-AUD-UNTRUSTED OIDCC-CODE-AZP-CLIENT-ID OIDCC-CODE-ALG-DEFAULT OIDCC-CODE-EXP OIDCC-CODE-NONCE OIDCC-IMPLICIT-NONCE OIDCC-STRING-CODE-POINT OIDCC-STRING-NO-NORMALIZATION
; Examples of the OpenID Connect Core predicates. Each expected verdict is
; derived from the quoted sentence of the clause, not from the predicate: sat
; means the predicate should hold on the example, unsat that it should not.
; A clause whose Condition is an ID Token or a flow does not apply to other
; JWTs, so its requirement holds vacuously there. A MAY or OPTIONAL clause is a
; predicate of taking the permitted choice; it does not hold where the choice
; is not taken or where the Condition that grants it is false, and neither of
; those is a violation of the standard.
(define-fun ex-obj ((name String) (v JsonValue)) JsonObject
  (store ((as const JsonObject) Absent) name (Present v)))
(define-fun ex-obj2 ((n1 String) (v1 JsonValue) (n2 String) (v2 JsonValue)) JsonObject
  (store (ex-obj n1 v1) n2 (Present v2)))
(define-fun ex-none () JsonObject ((as const JsonObject) Absent))
(define-fun ex-arr1 ((a String)) JsonValue (JStringArray (seq.unit a)))
(define-fun ex-arr2 ((a String) (b String)) JsonValue
  (JStringArray (seq.++ (seq.unit a) (seq.unit b))))
(define-fun ex-iss () String "https://server.example.com")
(define-fun ex-nonce () String "n-0S6_WzA2Mj")
; 50 ASCII characters; 255 = 5 * 50 + 5.
(define-fun ex-s50 () String "01234567890123456789012345678901234567890123456789")
(define-fun ex-s255 () String (str.++ ex-s50 ex-s50 ex-s50 ex-s50 ex-s50 "abcde"))
(define-fun ex-s256 () String (str.++ ex-s255 "f"))

; OIDCC-ISS-REQUIRED (§2): iss "REQUIRED" in an ID Token.
(push 1) (assert (std-oidc-iss-required (ex-obj "iss" (JString ex-iss)) true)) (check-sat) (pop 1) ; present: sat
(push 1) (assert (std-oidc-iss-required ex-none true)) (check-sat) (pop 1) ; missing: unsat
(push 1) (assert (std-oidc-iss-required ex-none false)) (check-sat) (pop 1) ; missing, not an ID Token: sat

; OIDCC-ISS-FORMAT (§2): "The iss value is a case-sensitive URL using the https
; scheme that contains scheme, host, and optionally, port number and path
; components and no query or fragment components." Presence is
; OIDCC-ISS-REQUIRED. The model leaves the URL syntax unformalized (host
; presence among it), so no example omits the host.
(push 1) (assert (std-oidc-iss-format (ex-obj "iss" (JString ex-iss)) true)) (check-sat) (pop 1) ; https with host: sat
(push 1) (assert (std-oidc-iss-format (ex-obj "iss" (JString "https://server.example.com:8443/tenant")) true)) (check-sat) (pop 1) ; port and path: sat
(push 1) (assert (std-oidc-iss-format (ex-obj "iss" (JString "http://server.example.com")) true)) (check-sat) (pop 1) ; http: unsat
(push 1) (assert (std-oidc-iss-format (ex-obj "iss" (JString "https://server.example.com?tenant=a")) true)) (check-sat) (pop 1) ; query: unsat
(push 1) (assert (std-oidc-iss-format (ex-obj "iss" (JString "https://server.example.com#a")) true)) (check-sat) (pop 1) ; fragment: unsat
(push 1) (assert (std-oidc-iss-format (ex-obj "iss" (JInteger 1)) true)) (check-sat) (pop 1) ; not a URL string: unsat
(push 1) (assert (std-oidc-iss-format ex-none true)) (check-sat) (pop 1) ; missing: sat
(push 1) (assert (std-oidc-iss-format (ex-obj "iss" (JString "http://server.example.com")) false)) (check-sat) (pop 1) ; http, not an ID Token: sat

; OIDCC-SUB-REQUIRED (§2): sub "REQUIRED" in an ID Token.
(push 1) (assert (std-oidc-sub-required (ex-obj "sub" (JString "24400320")) true)) (check-sat) (pop 1) ; present: sat
(push 1) (assert (std-oidc-sub-required ex-none true)) (check-sat) (pop 1) ; missing: unsat
(push 1) (assert (std-oidc-sub-required ex-none false)) (check-sat) (pop 1) ; missing, not an ID Token: sat

; OIDCC-SUB-LENGTH (§2): "It MUST NOT exceed 255 ASCII [RFC20] characters in
; length." Whether a non-ASCII sub violates the sentence is not decided by it,
; so no example uses one.
(push 1) (assert (std-oidc-sub-length (ex-obj "sub" (JString ex-s255)) true)) (check-sat) (pop 1) ; 255 characters: sat
(push 1) (assert (std-oidc-sub-length (ex-obj "sub" (JString ex-s256)) true)) (check-sat) (pop 1) ; 256 characters: unsat
(push 1) (assert (std-oidc-sub-length ex-none true)) (check-sat) (pop 1) ; missing: sat
(push 1) (assert (std-oidc-sub-length (ex-obj "sub" (JString ex-s256)) false)) (check-sat) (pop 1) ; 256 characters, not an ID Token: sat

; OIDCC-SUB-FORMAT (§2): "The sub value is a case-sensitive string."
(push 1) (assert (std-oidc-sub-format (ex-obj "sub" (JString "24400320")) true)) (check-sat) (pop 1) ; string: sat
(push 1) (assert (std-oidc-sub-format (ex-obj "sub" (JInteger 24400320)) true)) (check-sat) (pop 1) ; number: unsat
(push 1) (assert (std-oidc-sub-format ex-none true)) (check-sat) (pop 1) ; missing: sat
(push 1) (assert (std-oidc-sub-format (ex-obj "sub" (JInteger 24400320)) false)) (check-sat) (pop 1) ; number, not an ID Token: sat

; OIDCC-AUD-REQUIRED (§2): aud "REQUIRED" in an ID Token.
(push 1) (assert (std-oidc-aud-required (ex-obj "aud" (JString "s6BhdRkqt3")) true)) (check-sat) (pop 1) ; present: sat
(push 1) (assert (std-oidc-aud-required ex-none true)) (check-sat) (pop 1) ; missing: unsat
(push 1) (assert (std-oidc-aud-required ex-none false)) (check-sat) (pop 1) ; missing, not an ID Token: sat

; OIDCC-AUD-CLIENT-ID (§2): "It MUST contain the OAuth 2.0 client_id of the
; Relying Party as an audience value." aud values are case-sensitive strings
; (§2).
(push 1) (assert (std-oidc-aud-client-id (ex-obj "aud" (JString "s6BhdRkqt3")) true "s6BhdRkqt3")) (check-sat) (pop 1) ; string: sat
(push 1) (assert (std-oidc-aud-client-id (ex-obj "aud" (ex-arr2 "other" "s6BhdRkqt3")) true "s6BhdRkqt3")) (check-sat) (pop 1) ; in an array: sat
(push 1) (assert (std-oidc-aud-client-id (ex-obj "aud" (JString "other")) true "s6BhdRkqt3")) (check-sat) (pop 1) ; another audience: unsat
(push 1) (assert (std-oidc-aud-client-id (ex-obj "aud" (JString "S6BHDRKQT3")) true "s6BhdRkqt3")) (check-sat) (pop 1) ; different case: unsat
(push 1) (assert (std-oidc-aud-client-id ex-none true "s6BhdRkqt3")) (check-sat) (pop 1) ; missing: unsat
(push 1) (assert (std-oidc-aud-client-id (ex-obj "aud" (JString "other")) false "s6BhdRkqt3")) (check-sat) (pop 1) ; another audience, not an ID Token: sat

; OIDCC-AUD-OTHER (§2): "It MAY also contain identifiers for other audiences."
(push 1) (assert (std-oidc-aud-other (ex-obj "aud" (ex-arr2 "s6BhdRkqt3" "other")) true "s6BhdRkqt3" "other")) (check-sat) (pop 1) ; another audience: sat
(push 1) (assert (std-oidc-aud-other (ex-obj "aud" (ex-arr1 "s6BhdRkqt3")) true "s6BhdRkqt3" "other")) (check-sat) (pop 1) ; choice not taken: unsat
(push 1) (assert (std-oidc-aud-other (ex-obj "aud" (ex-arr1 "s6BhdRkqt3")) true "s6BhdRkqt3" "s6BhdRkqt3")) (check-sat) (pop 1) ; client_id is not another audience: unsat
(push 1) (assert (std-oidc-aud-other (ex-obj "aud" (ex-arr2 "s6BhdRkqt3" "other")) false "s6BhdRkqt3" "other")) (check-sat) (pop 1) ; not an ID Token: unsat

; OIDCC-AUD-FORMAT (§2): "In the general case, the aud value is an array of
; case-sensitive strings." A single string is the special case of
; OIDCC-AUD-SINGLE-STRING. Presence is OIDCC-AUD-REQUIRED.
(push 1) (assert (std-oidc-aud-format (ex-obj "aud" (ex-arr1 "s6BhdRkqt3")) true)) (check-sat) (pop 1) ; array: sat
(push 1) (assert (std-oidc-aud-format (ex-obj "aud" (JString "s6BhdRkqt3")) true)) (check-sat) (pop 1) ; string: unsat
(push 1) (assert (std-oidc-aud-format (ex-obj "aud" (JInteger 1)) true)) (check-sat) (pop 1) ; number: unsat
(push 1) (assert (std-oidc-aud-format ex-none true)) (check-sat) (pop 1) ; missing: sat
(push 1) (assert (std-oidc-aud-format (ex-obj "aud" (JInteger 1)) false)) (check-sat) (pop 1) ; number, not an ID Token: sat

; OIDCC-AUD-SINGLE-STRING (§2): "In the common special case when there is one
; audience, the aud value MAY be a single case-sensitive string."
(push 1) (assert (std-oidc-aud-single-string (ex-obj "aud" (JString "s6BhdRkqt3")) true true)) (check-sat) (pop 1) ; one audience, string: sat
(push 1) (assert (std-oidc-aud-single-string (ex-obj "aud" (ex-arr1 "s6BhdRkqt3")) true true)) (check-sat) (pop 1) ; one audience, array: unsat
(push 1) (assert (std-oidc-aud-single-string (ex-obj "aud" (JString "s6BhdRkqt3")) true false)) (check-sat) (pop 1) ; more audiences, string: unsat
(push 1) (assert (std-oidc-aud-single-string (ex-obj "aud" (JString "s6BhdRkqt3")) false true)) (check-sat) (pop 1) ; not an ID Token: unsat

; OIDCC-EXP-REQUIRED (§2): exp "REQUIRED" in an ID Token.
(push 1) (assert (std-oidc-exp-required (ex-obj "exp" (JInteger 1311281970)) true)) (check-sat) (pop 1) ; present: sat
(push 1) (assert (std-oidc-exp-required ex-none true)) (check-sat) (pop 1) ; missing: unsat
(push 1) (assert (std-oidc-exp-required ex-none false)) (check-sat) (pop 1) ; missing, not an ID Token: sat

; OIDCC-EXP-REJECT (§2): "Expiration time on or after which the ID Token MUST
; NOT be accepted by the RP when performing authentication with the OP. ...
; the current date/time MUST be before the expiration date/time". exp is a
; JSON number (OIDCC-EXP-FORMAT); OIDCC-EXP-LEEWAY relaxes the decision.
; Presence is OIDCC-EXP-REQUIRED.
(push 1) (assert (std-oidc-exp-reject (ex-obj "exp" (JInteger 1000)) true true 999 0.0)) (check-sat) (pop 1) ; before exp: sat
(push 1) (assert (std-oidc-exp-reject (ex-obj "exp" (JInteger 1000)) true true 1000 0.0)) (check-sat) (pop 1) ; at exp: unsat
(push 1) (assert (std-oidc-exp-reject (ex-obj "exp" (JInteger 1000)) true true 1001 0.0)) (check-sat) (pop 1) ; after exp: unsat
(push 1) (assert (std-oidc-exp-reject (ex-obj "exp" (JInteger 1000)) true true 1000 60.0)) (check-sat) (pop 1) ; at exp, within leeway: sat
(push 1) (assert (std-oidc-exp-reject (ex-obj "exp" (JInteger 1000)) true true 1060 60.0)) (check-sat) (pop 1) ; at exp plus leeway: unsat
(push 1) (assert (std-oidc-exp-reject (ex-obj "exp" (JFraction 1000.5)) true true 1000 0.0)) (check-sat) (pop 1) ; fractional exp, before: sat
(push 1) (assert (std-oidc-exp-reject ex-none true true 1000 0.0)) (check-sat) (pop 1) ; missing: sat
(push 1) (assert (std-oidc-exp-reject (ex-obj "exp" (JInteger 1000)) true false 2000 0.0)) (check-sat) (pop 1) ; not authenticating: sat
(push 1) (assert (std-oidc-exp-reject (ex-obj "exp" (JInteger 1000)) false true 2000 0.0)) (check-sat) (pop 1) ; not an ID Token: sat

; OIDCC-EXP-LEEWAY (§2): "Implementers MAY provide for some small leeway,
; usually no more than a few minutes, to account for clock skew." No leeway is
; the choice of not using the permission; a negative value narrows the
; decision and is no leeway. A leeway far beyond clock skew (a day) is not
; "small", but the predicate has no bound for it, since the sentence gives no
; number; no example tests it.
(push 1) (assert (std-oidc-exp-leeway 0.0)) (check-sat) (pop 1) ; none: sat
(push 1) (assert (std-oidc-exp-leeway 300.0)) (check-sat) (pop 1) ; five minutes: sat
(push 1) (assert (std-oidc-exp-leeway (- 1.0))) (check-sat) (pop 1) ; negative: unsat

; OIDCC-EXP-FORMAT (§2): "Its value is a JSON [RFC8259] number representing
; the number of seconds from 1970-01-01T00:00:00Z".
(push 1) (assert (std-oidc-exp-format (ex-obj "exp" (JInteger 1311281970)) true)) (check-sat) (pop 1) ; integer: sat
(push 1) (assert (std-oidc-exp-format (ex-obj "exp" (JFraction 1311281970.5)) true)) (check-sat) (pop 1) ; fraction: sat
(push 1) (assert (std-oidc-exp-format (ex-obj "exp" (JString "1311281970")) true)) (check-sat) (pop 1) ; string: unsat
(push 1) (assert (std-oidc-exp-format ex-none true)) (check-sat) (pop 1) ; missing: sat
(push 1) (assert (std-oidc-exp-format (ex-obj "exp" (JString "1311281970")) false)) (check-sat) (pop 1) ; string, not an ID Token: sat

; OIDCC-IAT-REQUIRED (§2): iat "REQUIRED" in an ID Token.
(push 1) (assert (std-oidc-iat-required (ex-obj "iat" (JInteger 1311280970)) true)) (check-sat) (pop 1) ; present: sat
(push 1) (assert (std-oidc-iat-required ex-none true)) (check-sat) (pop 1) ; missing: unsat
(push 1) (assert (std-oidc-iat-required ex-none false)) (check-sat) (pop 1) ; missing, not an ID Token: sat

; OIDCC-IAT-FORMAT (§2): "Its value is a JSON number representing the number
; of seconds from 1970-01-01T00:00:00Z".
(push 1) (assert (std-oidc-iat-format (ex-obj "iat" (JInteger 1311280970)) true)) (check-sat) (pop 1) ; integer: sat
(push 1) (assert (std-oidc-iat-format (ex-obj "iat" (JString "1311280970")) true)) (check-sat) (pop 1) ; string: unsat
(push 1) (assert (std-oidc-iat-format ex-none true)) (check-sat) (pop 1) ; missing: sat
(push 1) (assert (std-oidc-iat-format (ex-obj "iat" (JString "1311280970")) false)) (check-sat) (pop 1) ; string, not an ID Token: sat

; OIDCC-AUTH-TIME-REQUIRED (§2): "When a max_age request is made or when
; auth_time is requested as an Essential Claim, then this Claim is REQUIRED".
(push 1) (assert (std-oidc-auth-time-required (ex-obj "auth_time" (JInteger 1311280969)) true true)) (check-sat) (pop 1) ; requested, present: sat
(push 1) (assert (std-oidc-auth-time-required ex-none true true)) (check-sat) (pop 1) ; requested, missing: unsat
(push 1) (assert (std-oidc-auth-time-required ex-none true false)) (check-sat) (pop 1) ; not requested, missing: sat
(push 1) (assert (std-oidc-auth-time-required ex-none false true)) (check-sat) (pop 1) ; not an ID Token: sat

; OIDCC-AUTH-TIME-OPTIONAL (§2): "otherwise, its inclusion is OPTIONAL." The
; predicate is the choice of omitting auth_time; including it is also allowed.
(push 1) (assert (std-oidc-auth-time-omitted ex-none true false)) (check-sat) (pop 1) ; not requested, omitted: sat
(push 1) (assert (std-oidc-auth-time-omitted (ex-obj "auth_time" (JInteger 1311280969)) true false)) (check-sat) (pop 1) ; included: unsat
(push 1) (assert (std-oidc-auth-time-omitted ex-none true true)) (check-sat) (pop 1) ; requested, omission not allowed: unsat
(push 1) (assert (std-oidc-auth-time-omitted ex-none false false)) (check-sat) (pop 1) ; not an ID Token: unsat

; OIDCC-NONCE-VERIFY (§2): "If present in the ID Token, Clients MUST verify
; that the nonce Claim Value is equal to the value of the nonce parameter sent
; in the Authentication Request." nonce is a case-sensitive string (§2).
(push 1) (assert (std-oidc-nonce-verify (ex-obj "nonce" (JString ex-nonce)) true ex-nonce)) (check-sat) (pop 1) ; equal: sat
(push 1) (assert (std-oidc-nonce-verify (ex-obj "nonce" (JString "other")) true ex-nonce)) (check-sat) (pop 1) ; different: unsat
(push 1) (assert (std-oidc-nonce-verify (ex-obj "nonce" (JString "N-0S6_WZA2MJ")) true ex-nonce)) (check-sat) (pop 1) ; different case: unsat
(push 1) (assert (std-oidc-nonce-verify ex-none true ex-nonce)) (check-sat) (pop 1) ; not present: sat
(push 1) (assert (std-oidc-nonce-verify (ex-obj "nonce" (JString "other")) false ex-nonce)) (check-sat) (pop 1) ; not an ID Token: sat

; OIDCC-NONCE-INCLUDE (§2): "If present in the Authentication Request,
; Authorization Servers MUST include a nonce Claim in the ID Token with the
; Claim Value being the nonce value sent in the Authentication Request."
(push 1) (assert (std-oidc-nonce-include (ex-obj "nonce" (JString ex-nonce)) true true ex-nonce)) (check-sat) (pop 1) ; included: sat
(push 1) (assert (std-oidc-nonce-include ex-none true true ex-nonce)) (check-sat) (pop 1) ; omitted: unsat
(push 1) (assert (std-oidc-nonce-include (ex-obj "nonce" (JString "other")) true true ex-nonce)) (check-sat) (pop 1) ; another value: unsat
(push 1) (assert (std-oidc-nonce-include ex-none true false ex-nonce)) (check-sat) (pop 1) ; not sent: sat
(push 1) (assert (std-oidc-nonce-include ex-none false true ex-nonce)) (check-sat) (pop 1) ; not an ID Token: sat

; OIDCC-NONCE-FORMAT (§2): "The nonce value is a case-sensitive string."
(push 1) (assert (std-oidc-nonce-format (ex-obj "nonce" (JString ex-nonce)) true)) (check-sat) (pop 1) ; string: sat
(push 1) (assert (std-oidc-nonce-format (ex-obj "nonce" (JInteger 1)) true)) (check-sat) (pop 1) ; number: unsat
(push 1) (assert (std-oidc-nonce-format ex-none true)) (check-sat) (pop 1) ; missing: sat
(push 1) (assert (std-oidc-nonce-format (ex-obj "nonce" (JInteger 1)) false)) (check-sat) (pop 1) ; number, not an ID Token: sat

; OIDCC-ACR-OPTIONAL, OIDCC-AMR-OPTIONAL, OIDCC-AZP-OPTIONAL (§2): each Claim
; is "OPTIONAL" in an ID Token. The predicates are the choice of omitting the
; Claim; including it is also allowed.
(push 1) (assert (std-oidc-acr-omitted ex-none true)) (check-sat) (pop 1) ; acr omitted: sat
(push 1) (assert (std-oidc-acr-omitted (ex-obj "acr" (JString "0")) true)) (check-sat) (pop 1) ; acr included: unsat
(push 1) (assert (std-oidc-acr-omitted ex-none false)) (check-sat) (pop 1) ; acr, not an ID Token: unsat
(push 1) (assert (std-oidc-amr-omitted ex-none true)) (check-sat) (pop 1) ; amr omitted: sat
(push 1) (assert (std-oidc-amr-omitted (ex-obj "amr" (ex-arr1 "pwd")) true)) (check-sat) (pop 1) ; amr included: unsat
(push 1) (assert (std-oidc-amr-omitted ex-none false)) (check-sat) (pop 1) ; amr, not an ID Token: unsat
(push 1) (assert (std-oidc-azp-omitted ex-none true)) (check-sat) (pop 1) ; azp omitted: sat
(push 1) (assert (std-oidc-azp-omitted (ex-obj "azp" (JString "s6BhdRkqt3")) true)) (check-sat) (pop 1) ; azp included: unsat
(push 1) (assert (std-oidc-azp-omitted ex-none false)) (check-sat) (pop 1) ; azp, not an ID Token: unsat

; OIDCC-AZP-CLIENT-ID (§2): "If present, it MUST contain the OAuth 2.0 Client
; ID of this party", the authorized party.
(push 1) (assert (std-oidc-azp-client-id (ex-obj "azp" (JString "s6BhdRkqt3")) true "s6BhdRkqt3")) (check-sat) (pop 1) ; the party: sat
(push 1) (assert (std-oidc-azp-client-id (ex-obj "azp" (JString "other")) true "s6BhdRkqt3")) (check-sat) (pop 1) ; another party: unsat
(push 1) (assert (std-oidc-azp-client-id ex-none true "s6BhdRkqt3")) (check-sat) (pop 1) ; not present: sat
(push 1) (assert (std-oidc-azp-client-id (ex-obj "azp" (JString "other")) false "s6BhdRkqt3")) (check-sat) (pop 1) ; not an ID Token: sat

; OIDCC-CLAIM-UNKNOWN-IGNORE (§2): "Any Claims used that are not understood
; MUST be ignored." Ignoring means the outcome is the same with the Claim
; removed.
(push 1) (assert (std-oidc-claim-unknown-ignore true false true true)) (check-sat) (pop 1) ; same outcome: sat
(push 1) (assert (std-oidc-claim-unknown-ignore true false false true)) (check-sat) (pop 1) ; rejected for the Claim: unsat
(push 1) (assert (std-oidc-claim-unknown-ignore true true false true)) (check-sat) (pop 1) ; understood: sat
(push 1) (assert (std-oidc-claim-unknown-ignore false false false true)) (check-sat) (pop 1) ; not an ID Token: sat

; OIDCC-ALG-NONE (§2): "ID Tokens MUST NOT use none as the alg value unless
; the Response Type used returns no ID Token from the Authorization Endpoint
; ... and the Client explicitly requested the use of none at Registration
; time."
(push 1) (assert (std-oidc-alg-none (ex-obj "alg" (JString "RS256")) true false)) (check-sat) (pop 1) ; RS256: sat
(push 1) (assert (std-oidc-alg-none (ex-obj "alg" (JString "none")) true false)) (check-sat) (pop 1) ; none, not allowed: unsat
(push 1) (assert (std-oidc-alg-none (ex-obj "alg" (JString "none")) true true)) (check-sat) (pop 1) ; none, allowed: sat
(push 1) (assert (std-oidc-alg-none (ex-obj "alg" (JString "none")) false false)) (check-sat) (pop 1) ; none, not an ID Token: sat

; OIDCC-KEY-HEADER-AVOID (§2): "ID Tokens SHOULD NOT use the JWS or JWE x5u,
; x5c, jku, or jwk Header Parameter fields." kid is not among them.
(push 1) (assert (std-oidc-key-header-avoid (ex-obj2 "alg" (JString "RS256") "kid" (JString "1e9gdk7")) true)) (check-sat) (pop 1) ; alg and kid: sat
(push 1) (assert (std-oidc-key-header-avoid (ex-obj "x5u" (JString "https://server.example.com/c.pem")) true)) (check-sat) (pop 1) ; x5u: unsat
(push 1) (assert (std-oidc-key-header-avoid (ex-obj "x5c" (ex-arr1 "MIIC")) true)) (check-sat) (pop 1) ; x5c: unsat
(push 1) (assert (std-oidc-key-header-avoid (ex-obj "jku" (JString "https://server.example.com/jwks")) true)) (check-sat) (pop 1) ; jku: unsat
(push 1) (assert (std-oidc-key-header-avoid (ex-obj "jwk" JObject) true)) (check-sat) (pop 1) ; jwk: unsat
(push 1) (assert (std-oidc-key-header-avoid (ex-obj "jwk" JObject) false)) (check-sat) (pop 1) ; jwk, not an ID Token: sat

; OIDCC-CODE-ISS-MATCH (§3.1.3.7): "The Issuer Identifier for the OpenID
; Provider ... MUST exactly match the value of the iss (issuer) Claim." The
; comparison is code point equality with no normalization (§14), and the
; Issuer Identifier is case-sensitive (§1.2).
(push 1) (assert (std-oidc-code-iss-match (ex-obj "iss" (JString ex-iss)) true ex-iss)) (check-sat) (pop 1) ; exact: sat
(push 1) (assert (std-oidc-code-iss-match (ex-obj "iss" (JString "https://server.example.com/")) true ex-iss)) (check-sat) (pop 1) ; trailing slash: unsat
(push 1) (assert (std-oidc-code-iss-match (ex-obj "iss" (JString "https://Server.Example.com")) true ex-iss)) (check-sat) (pop 1) ; different case: unsat
(push 1) (assert (std-oidc-code-iss-match ex-none true ex-iss)) (check-sat) (pop 1) ; missing: unsat
(push 1) (assert (std-oidc-code-iss-match ex-none false ex-iss)) (check-sat) (pop 1) ; not the Authorization Code Flow: sat

; OIDCC-CODE-AUD-CLIENT (§3.1.3.7): "The Client MUST validate that the aud
; (audience) Claim contains its client_id value ... The ID Token MUST be
; rejected if the ID Token does not list the Client as a valid audience".
(push 1) (assert (std-oidc-code-aud-client (ex-obj "aud" (JString "s6BhdRkqt3")) true "s6BhdRkqt3")) (check-sat) (pop 1) ; string: sat
(push 1) (assert (std-oidc-code-aud-client (ex-obj "aud" (ex-arr2 "partner" "s6BhdRkqt3")) true "s6BhdRkqt3")) (check-sat) (pop 1) ; in an array: sat
(push 1) (assert (std-oidc-code-aud-client (ex-obj "aud" (ex-arr1 "partner")) true "s6BhdRkqt3")) (check-sat) (pop 1) ; not listed: unsat
(push 1) (assert (std-oidc-code-aud-client ex-none true "s6BhdRkqt3")) (check-sat) (pop 1) ; missing: unsat
(push 1) (assert (std-oidc-code-aud-client ex-none false "s6BhdRkqt3")) (check-sat) (pop 1) ; not the Authorization Code Flow: sat

; OIDCC-CODE-AUD-MULTIPLE (§3.1.3.7): "The aud (audience) Claim MAY contain
; an array with more than one element."
(push 1) (assert (std-oidc-code-aud-multiple (ex-obj "aud" (ex-arr2 "s6BhdRkqt3" "partner")) true)) (check-sat) (pop 1) ; two elements: sat
(push 1) (assert (std-oidc-code-aud-multiple (ex-obj "aud" (ex-arr1 "s6BhdRkqt3")) true)) (check-sat) (pop 1) ; one element: unsat
(push 1) (assert (std-oidc-code-aud-multiple (ex-obj "aud" (JString "s6BhdRkqt3")) true)) (check-sat) (pop 1) ; string: unsat
(push 1) (assert (std-oidc-code-aud-multiple (ex-obj "aud" (ex-arr2 "s6BhdRkqt3" "partner")) false)) (check-sat) (pop 1) ; not the Authorization Code Flow: unsat

; OIDCC-CODE-AUD-UNTRUSTED (§3.1.3.7): "The ID Token MUST be rejected if ...
; it contains additional audiences not trusted by the Client." The Client
; trusts its client_id and partner. Z3 returns unknown for the quantifier over
; the elements of a concrete array aud, so the examples that decide the
; verdict use a string aud. A missing aud contains no untrusted audience;
; requiring aud is OIDCC-CODE-AUD-CLIENT.
(push 1) (assert (std-oidc-code-aud-untrusted (ex-obj "aud" (JString "s6BhdRkqt3")) true (store (store ((as const (Array String Bool)) false) "s6BhdRkqt3" true) "partner" true))) (check-sat) (pop 1) ; client_id alone: sat
(push 1) (assert (std-oidc-code-aud-untrusted (ex-obj "aud" (JString "evil")) true (store (store ((as const (Array String Bool)) false) "s6BhdRkqt3" true) "partner" true))) (check-sat) (pop 1) ; untrusted audience: unsat
(push 1) (assert (std-oidc-code-aud-untrusted ex-none true (store (store ((as const (Array String Bool)) false) "s6BhdRkqt3" true) "partner" true))) (check-sat) (pop 1) ; missing: sat
(push 1) (assert (std-oidc-code-aud-untrusted (ex-obj "aud" (ex-arr2 "s6BhdRkqt3" "evil")) false (store (store ((as const (Array String Bool)) false) "s6BhdRkqt3" true) "partner" true))) (check-sat) (pop 1) ; not the Authorization Code Flow: sat

; OIDCC-CODE-AZP-CLIENT-ID (§3.1.3.7): "This validation MAY include that when
; an azp (authorized party) Claim is present, the Client SHOULD verify that its
; client_id is the Claim Value." The predicate is the check when the
; validation includes it.
(push 1) (assert (std-oidc-code-azp-client-id (ex-obj "azp" (JString "s6BhdRkqt3")) true "s6BhdRkqt3")) (check-sat) (pop 1) ; its client_id: sat
(push 1) (assert (std-oidc-code-azp-client-id (ex-obj "azp" (JString "other")) true "s6BhdRkqt3")) (check-sat) (pop 1) ; another client: unsat
(push 1) (assert (std-oidc-code-azp-client-id ex-none true "s6BhdRkqt3")) (check-sat) (pop 1) ; not present: sat
(push 1) (assert (std-oidc-code-azp-client-id (ex-obj "azp" (JString "other")) false "s6BhdRkqt3")) (check-sat) (pop 1) ; not the Authorization Code Flow: sat

; OIDCC-CODE-ALG-DEFAULT (§3.1.3.7): "The alg value SHOULD be the default of
; RS256 or the algorithm sent by the Client in the id_token_signed_response_alg
; parameter during Registration."
(push 1) (assert (std-oidc-code-alg-default (ex-obj "alg" (JString "RS256")) true "RS256")) (check-sat) (pop 1) ; default RS256: sat
(push 1) (assert (std-oidc-code-alg-default (ex-obj "alg" (JString "HS256")) true "RS256")) (check-sat) (pop 1) ; HS256 against the default: unsat
(push 1) (assert (std-oidc-code-alg-default (ex-obj "alg" (JString "ES256")) true "ES256")) (check-sat) (pop 1) ; registered ES256: sat
(push 1) (assert (std-oidc-code-alg-default (ex-obj "alg" (JString "HS256")) false "RS256")) (check-sat) (pop 1) ; not the Authorization Code Flow: sat

; OIDCC-CODE-EXP (§3.1.3.7): "The current time MUST be before the time
; represented by the exp Claim." OIDCC-EXP-LEEWAY relaxes the decision.
(push 1) (assert (std-oidc-code-exp (ex-obj "exp" (JInteger 1000)) true 999 0.0)) (check-sat) (pop 1) ; before exp: sat
(push 1) (assert (std-oidc-code-exp (ex-obj "exp" (JInteger 1000)) true 1000 0.0)) (check-sat) (pop 1) ; at exp: unsat
(push 1) (assert (std-oidc-code-exp (ex-obj "exp" (JInteger 1000)) true 1030 60.0)) (check-sat) (pop 1) ; within leeway: sat
(push 1) (assert (std-oidc-code-exp (ex-obj "exp" (JInteger 1000)) false 2000 0.0)) (check-sat) (pop 1) ; not the Authorization Code Flow: sat

; OIDCC-CODE-NONCE (§3.1.3.7): "If a nonce value was sent in the
; Authentication Request, a nonce Claim MUST be present and its value checked
; to verify that it is the same value as the one that was sent".
(push 1) (assert (std-oidc-code-nonce (ex-obj "nonce" (JString ex-nonce)) true true ex-nonce)) (check-sat) (pop 1) ; same: sat
(push 1) (assert (std-oidc-code-nonce ex-none true true ex-nonce)) (check-sat) (pop 1) ; missing: unsat
(push 1) (assert (std-oidc-code-nonce (ex-obj "nonce" (JString "other")) true true ex-nonce)) (check-sat) (pop 1) ; different: unsat
(push 1) (assert (std-oidc-code-nonce ex-none true false ex-nonce)) (check-sat) (pop 1) ; not sent: sat

; OIDCC-IMPLICIT-NONCE (§3.2.2.11): "The value of the nonce Claim MUST be
; checked to verify that it is the same value as the one that was sent in the
; Authentication Request." nonce is REQUIRED in the request (§3.2.2.1).
(push 1) (assert (std-oidc-implicit-nonce (ex-obj "nonce" (JString ex-nonce)) true ex-nonce)) (check-sat) (pop 1) ; same: sat
(push 1) (assert (std-oidc-implicit-nonce ex-none true ex-nonce)) (check-sat) (pop 1) ; missing: unsat
(push 1) (assert (std-oidc-implicit-nonce (ex-obj "nonce" (JString "other")) true ex-nonce)) (check-sat) (pop 1) ; different: unsat
(push 1) (assert (std-oidc-implicit-nonce ex-none false ex-nonce)) (check-sat) (pop 1) ; not the Implicit Flow: sat

; OIDCC-STRING-CODE-POINT, OIDCC-STRING-NO-NORMALIZATION (§14): "Unicode
; Normalization [USA15] MUST NOT be applied at any point to either the JSON
; string or to the string it is to be compared against. Comparisons between
; the two strings MUST be performed as a Unicode code point to code point
; equality comparison." Canonically equivalent strings with different code
; points are therefore not equal.
(push 1) (assert (std-oidc-string-equal "caf\u{e9}" "caf\u{e9}")) (check-sat) (pop 1) ; same code points: sat
(push 1) (assert (std-oidc-string-equal "caf\u{e9}" "cafe\u{301}")) (check-sat) (pop 1) ; NFC against NFD: unsat
(push 1) (assert (std-oidc-string-equal "\u{212b}" "\u{c5}")) (check-sat) (pop 1) ; ANGSTROM SIGN against A WITH RING ABOVE: unsat
(push 1) (assert (std-oidc-string-equal "s6BhdRkqt3" "S6BHDRKQT3")) (check-sat) (pop 1) ; different case: unsat
