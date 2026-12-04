; expect: sat unsat sat unsat unsat sat unsat unsat sat sat sat unsat sat sat sat unsat unsat unsat sat sat unsat sat sat sat unsat unsat unsat sat sat unsat sat sat unsat sat sat sat unsat sat sat sat sat unsat sat sat sat sat unsat unsat unsat unsat unsat sat
; trace:examples RFC8725-ALG-SET-SPECIFY RFC8725-ALG-SET-RESTRICT RFC8725-ALG-CURRENT RFC8725-ALG-NONE-GENERATE RFC8725-ALG-NONE-CONSUME RFC8725-SUB-VALIDATE RFC8725-AUD-REQUIRED RFC8725-AUD-VALIDATE RFC8725-JKU-X5U-SSRF RFC8725-KIND-CONFUSION-MITIGATE RFC8725-KIND-EXCLUSIVE RFC8725-TYP-PREFIX-OMIT RFC8725-TYP-MEDIA-TYPE
; Examples of the RFC 8725 predicates. Each expected verdict is derived from
; the quoted sentence of the clause, not from the predicate: sat means the
; predicate should hold on the example, unsat that it should not.
(define-fun ex-obj ((name String) (v JsonValue)) JsonObject
  (store ((as const JsonObject) Absent) name (Present v)))
(define-fun ex-none () JsonObject ((as const JsonObject) Absent))
(define-fun ex-set1 ((a String)) (Array String Bool)
  (store ((as const (Array String Bool)) false) a true))
(define-fun ex-set2 ((a String) (b String)) (Array String Bool)
  (store (ex-set1 a) b true))

; RFC8725-ALG-SET-SPECIFY, RFC8725-ALG-SET-RESTRICT (§3.1): "Libraries MUST
; enable the caller to specify a supported set of algorithms and MUST NOT use
; any other algorithms". The set is the caller's; an alg outside it is "any
; other algorithm". alg is a case-sensitive string (RFC 7515 §4.1.1), so rs256
; is not RS256.
(push 1) (assert (std-alg-set-restrict (ex-obj "alg" (JString "RS256")) (ex-set1 "RS256"))) (check-sat) (pop 1) ; in the set: sat
(push 1) (assert (std-alg-set-restrict (ex-obj "alg" (JString "HS256")) (ex-set1 "RS256"))) (check-sat) (pop 1) ; outside the set: unsat
(push 1) (assert (std-alg-set-restrict (ex-obj "alg" (JString "ES256")) (ex-set1 "ES256"))) (check-sat) (pop 1) ; another caller's set: sat
(push 1) (assert (std-alg-set-restrict (ex-obj "alg" (JString "rs256")) (ex-set1 "RS256"))) (check-sat) (pop 1) ; different case: unsat
(push 1) (assert (std-alg-set-restrict (ex-obj "alg" (JString "none")) (ex-set1 "RS256"))) (check-sat) (pop 1) ; none outside the set: unsat

; RFC8725-ALG-CURRENT (§3.2): "applications MUST only allow the use of
; cryptographically current algorithms that meet the security requirements of
; the application". Which algorithms are current is the application's set.
(push 1) (assert (std-alg-current (ex-obj "alg" (JString "ES256")) (ex-set2 "RS256" "ES256"))) (check-sat) (pop 1) ; current: sat
(push 1) (assert (std-alg-current (ex-obj "alg" (JString "none")) (ex-set2 "RS256" "ES256"))) (check-sat) (pop 1) ; not current: unsat

; RFC8725-ALG-NONE-GENERATE (§3.2): "JWT libraries SHOULD NOT generate JWTs
; using "none" unless explicitly requested to do so by the caller."
(push 1) (assert (std-alg-none-generate (ex-obj "alg" (JString "none")) false)) (check-sat) (pop 1) ; none, not requested: unsat
(push 1) (assert (std-alg-none-generate (ex-obj "alg" (JString "none")) true)) (check-sat) (pop 1) ; none, requested: sat
(push 1) (assert (std-alg-none-generate (ex-obj "alg" (JString "RS256")) false)) (check-sat) (pop 1) ; RS256: sat

; RFC8725-ALG-NONE-CONSUME (§3.2): "JWT libraries SHOULD NOT consume JWTs
; using "none" unless explicitly requested by the caller." "None" is not the
; algorithm none, since alg is case-sensitive (RFC 7515 §4.1.1); rejecting it
; is the work of RFC8725-ALG-SET-RESTRICT, not of this clause.
(push 1) (assert (std-alg-none-consume (ex-obj "alg" (JString "RS256")) false)) (check-sat) (pop 1) ; RS256: sat
(push 1) (assert (std-alg-none-consume (ex-obj "alg" (JString "none")) false)) (check-sat) (pop 1) ; none, not requested: unsat
(push 1) (assert (std-alg-none-consume (ex-obj "alg" (JString "none")) true)) (check-sat) (pop 1) ; none, requested: sat
(push 1) (assert (std-alg-none-consume (ex-obj "alg" (JString "None")) false)) (check-sat) (pop 1) ; None: sat

; RFC8725-SUB-VALIDATE (§3.8): "when the JWT contains a "sub" (subject)
; claim, the application MUST validate that the subject value corresponds to a
; valid subject ... If the issuer, subject, or the pair are invalid, the
; application MUST reject the JWT." sub is a case-sensitive StringOrURI
; (RFC 7519 §4.1.2), so a number or a value differing in case is not the valid
; subject.
(push 1) (assert (std-sub-validate (ex-obj "sub" (JString "repo:octo/app")) (ex-set1 "repo:octo/app"))) (check-sat) (pop 1) ; valid: sat
(push 1) (assert (std-sub-validate (ex-obj "sub" (JString "repo:octo/other")) (ex-set1 "repo:octo/app"))) (check-sat) (pop 1) ; invalid: unsat
(push 1) (assert (std-sub-validate (ex-obj "sub" (JString "Repo:octo/app")) (ex-set1 "repo:octo/app"))) (check-sat) (pop 1) ; different case: unsat
(push 1) (assert (std-sub-validate (ex-obj "sub" (JInteger 42)) (ex-set1 "repo:octo/app"))) (check-sat) (pop 1) ; number: unsat
(push 1) (assert (std-sub-validate ex-none (ex-set1 "repo:octo/app"))) (check-sat) (pop 1) ; no sub, outside the Condition: sat

; RFC8725-AUD-REQUIRED (§3.9): "If the same issuer can issue JWTs that are
; intended for use by more than one relying party or application, the JWT MUST
; contain an "aud" (audience) claim". The model formalizes only the presence;
; that the value tells intended parties apart is not formalized, so no
; example uses a value shared by all recipients.
(push 1) (assert (std-aud-required (ex-obj "aud" (JString "gates")) true)) (check-sat) (pop 1) ; aud, many recipients: sat
(push 1) (assert (std-aud-required ex-none true)) (check-sat) (pop 1) ; no aud, many recipients: unsat
(push 1) (assert (std-aud-required ex-none false)) (check-sat) (pop 1) ; no aud, one recipient: sat

; RFC8725-AUD-VALIDATE (§3.9): "In such cases, the relying party or
; application MUST validate the audience value, and if the audience value is
; not present or not associated with the recipient, it MUST reject the JWT."
; aud is a StringOrURI or an array of them, compared case-sensitively
; (RFC 7519 §4.1.3).
(push 1) (assert (std-aud-validate (ex-obj "aud" (JString "gates")) "gates" true)) (check-sat) (pop 1) ; the recipient: sat
(push 1) (assert (std-aud-validate (ex-obj "aud" (JStringArray (seq.++ (seq.unit "other") (seq.unit "gates")))) "gates" true)) (check-sat) (pop 1) ; array with the recipient: sat
(push 1) (assert (std-aud-validate (ex-obj "aud" (JString "other")) "gates" true)) (check-sat) (pop 1) ; another recipient: unsat
(push 1) (assert (std-aud-validate (ex-obj "aud" (JString "GATES")) "gates" true)) (check-sat) (pop 1) ; different case: unsat
(push 1) (assert (std-aud-validate ex-none "gates" true)) (check-sat) (pop 1) ; not present: unsat
(push 1) (assert (std-aud-validate ex-none "gates" false)) (check-sat) (pop 1) ; not present, one recipient: sat

; RFC8725-JKU-X5U-SSRF (§3.10): "blindly following a "jku" ... or "x5u" ...
; header ... could result in server-side request forgery (SSRF) attacks.
; Applications SHOULD protect against such attacks, e.g., by matching the URL
; to a whitelist of allowed locations".
(push 1) (assert (std-jku-x5u-ssrf true true)) (check-sat) (pop 1) ; followed, allowed location: sat
(push 1) (assert (std-jku-x5u-ssrf true false)) (check-sat) (pop 1) ; followed blindly: unsat
(push 1) (assert (std-jku-x5u-ssrf false false)) (check-sat) (pop 1) ; not followed: sat

; RFC8725-KIND-CONFUSION-MITIGATE (§2.8): "If the JWT could be used in an
; application context in which it could be confused with other kinds of JWTs,
; then mitigations MUST be employed to prevent these substitution attacks."
(push 1) (assert (std-kind-confusion-mitigate true true false)) (check-sat) (pop 1) ; other kind rejected: sat
(push 1) (assert (std-kind-confusion-mitigate true true true)) (check-sat) (pop 1) ; other kind substituted: unsat
(push 1) (assert (std-kind-confusion-mitigate true false true)) (check-sat) (pop 1) ; own kind accepted: sat
(push 1) (assert (std-kind-confusion-mitigate false true true)) (check-sat) (pop 1) ; no confusion possible: sat

; RFC8725-KIND-EXCLUSIVE (§3.12): "If more than one kind of JWT can be issued
; by the same issuer, the validation rules for those JWTs MUST be written such
; that they are mutually exclusive, rejecting JWTs of the wrong kind."
(push 1) (assert (std-kind-exclusive true true false)) (check-sat) (pop 1) ; accepted as one kind: sat
(push 1) (assert (std-kind-exclusive true true true)) (check-sat) (pop 1) ; accepted as both kinds: unsat
(push 1) (assert (std-kind-exclusive true false false)) (check-sat) (pop 1) ; accepted as neither: sat
(push 1) (assert (std-kind-exclusive false true true)) (check-sat) (pop 1) ; one kind per issuer: sat

; RFC8725-TYP-PREFIX-OMIT (§3.11): "it is RECOMMENDED that the "application/"
; prefix be omitted from the "typ" value", per RFC 7515 §4.1.9, which omits it
; "when no other '/' appears in the media type value". typ is OPTIONAL
; (RFC 7515 §4.1.9), and without typ there is no prefix to omit. Media types
; are case-insensitive (RFC 7515 §4.1.9), which the model does not represent
; (RFC7515-TYP-CASE is unformalized), so the examples use lower case only.
(push 1) (assert (std-typ-prefix-omitted (ex-obj "typ" (JString "secevent+jwt")))) (check-sat) (pop 1) ; omitted: sat
(push 1) (assert (std-typ-prefix-omitted (ex-obj "typ" (JString "JWT")))) (check-sat) (pop 1) ; JWT: sat
(push 1) (assert (std-typ-prefix-omitted (ex-obj "typ" (JString "application/secevent+jwt")))) (check-sat) (pop 1) ; with the prefix: unsat
(push 1) (assert (std-typ-prefix-omitted ex-none)) (check-sat) (pop 1) ; no typ: sat

; RFC8725-TYP-MEDIA-TYPE (§3.11): "When explicit typing is employed for a JWT,
; it is RECOMMENDED that a media type name of the format
; "application/example+jwt" be used, where "example" is replaced by the
; identifier for the specific kind of JWT." The value without "application/"
; is the same media type (RFC 7515 §4.1.9); whether the prefix is omitted is
; RFC8725-TYP-PREFIX-OMIT. A value with an empty identifier, another top-level
; type, or another suffix is not of the format.
(push 1) (assert (std-typ-media-type (ex-obj "typ" (JString "secevent+jwt")) true)) (check-sat) (pop 1) ; secevent+jwt: sat
(push 1) (assert (std-typ-media-type (ex-obj "typ" (JString "at+jwt")) true)) (check-sat) (pop 1) ; at+jwt: sat
(push 1) (assert (std-typ-media-type (ex-obj "typ" (JString "application/secevent+jwt")) true)) (check-sat) (pop 1) ; with the prefix: sat
(push 1) (assert (std-typ-media-type (ex-obj "typ" (JString "JWT")) true)) (check-sat) (pop 1) ; JWT: unsat
(push 1) (assert (std-typ-media-type (ex-obj "typ" (JString "secevent+json")) true)) (check-sat) (pop 1) ; another suffix: unsat
(push 1) (assert (std-typ-media-type (ex-obj "typ" (JString "+jwt")) true)) (check-sat) (pop 1) ; no identifier: unsat
(push 1) (assert (std-typ-media-type (ex-obj "typ" (JString "application/+jwt")) true)) (check-sat) (pop 1) ; no identifier after the prefix: unsat
(push 1) (assert (std-typ-media-type (ex-obj "typ" (JString "text/secevent+jwt")) true)) (check-sat) (pop 1) ; another top-level type: unsat
(push 1) (assert (std-typ-media-type (ex-obj "typ" (JString "JWT")) false)) (check-sat) (pop 1) ; no explicit typing: sat
