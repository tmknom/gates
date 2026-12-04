; expect: sat unsat unsat unsat sat sat sat sat sat unsat sat unsat sat sat sat unsat
; trace:examples RFC7518-NONE-CREATE RFC7518-NONE-ACCEPT-SPECIFIED RFC7518-NONE-PER-OBJECT RFC7518-NONE-ACCEPT-DEFAULT RFC7518-NONE-GLOBAL
; Examples of the RFC 7518 predicates on the none algorithm. Each expected
; verdict follows from the cited sentence of RFC 7518 §3.6: sat where the header
; and the chosen conditions satisfy the clause, unsat where they violate it.
; The alg value is case-sensitive (RFC 7515 §4.1.1), so "None" is not none.

(define-fun e7518-alg ((a String)) Header
  (store ((as const Header) Absent) "alg" (Present (JString a))))

; RFC7518-NONE-CREATE: "JWSs MAY also be created that do not provide integrity
; protection." The predicate is the choice the clause permits, an Unsecured
; JWS, which uses the alg value none.
(push 1) (assert (std-none-create (e7518-alg "none"))) (check-sat) (pop 1) ; none: sat
(push 1) (assert (std-none-create (e7518-alg "RS256"))) (check-sat) (pop 1) ; RS256: unsat
(push 1) (assert (std-none-create (e7518-alg "None"))) (check-sat) (pop 1) ; None: unsat

; RFC7518-NONE-ACCEPT-SPECIFIED: "Implementations that support Unsecured JWSs
; MUST NOT accept such objects as valid unless the application specifies that
; it is acceptable for a specific object to not be integrity protected." The
; arguments are the accepted header, support and the application's indication.
(push 1) (assert (std-none-accept-specified (e7518-alg "none") true false)) (check-sat) (pop 1) ; none accepted, not specified: unsat
(push 1) (assert (std-none-accept-specified (e7518-alg "none") true true)) (check-sat) (pop 1) ; none accepted, specified: sat
(push 1) (assert (std-none-accept-specified (e7518-alg "none") false false)) (check-sat) (pop 1) ; no support for Unsecured JWSs: sat
(push 1) (assert (std-none-accept-specified (e7518-alg "RS256") true false)) (check-sat) (pop 1) ; RS256: sat
(push 1) (assert (std-none-accept-specified (e7518-alg "None") true false)) (check-sat) (pop 1) ; None: sat

; RFC7518-NONE-PER-OBJECT: "applications ... SHOULD signal acceptance on a
; per-object basis." The accepted header and the per-object indication.
(push 1) (assert (std-none-per-object (e7518-alg "none") true)) (check-sat) (pop 1) ; none, per object: sat
(push 1) (assert (std-none-per-object (e7518-alg "none") false)) (check-sat) (pop 1) ; none, not per object: unsat
(push 1) (assert (std-none-per-object (e7518-alg "RS256") false)) (check-sat) (pop 1) ; RS256: sat

; RFC7518-NONE-ACCEPT-DEFAULT: "Implementations MUST NOT accept Unsecured JWSs
; by default." The accepted header and whether the implementation was
; configured to accept them.
(push 1) (assert (std-none-accept-default (e7518-alg "none") false)) (check-sat) (pop 1) ; none by default: unsat
(push 1) (assert (std-none-accept-default (e7518-alg "none") true)) (check-sat) (pop 1) ; none configured: sat
(push 1) (assert (std-none-accept-default (e7518-alg "RS256") false)) (check-sat) (pop 1) ; RS256 by default: sat

; RFC7518-NONE-GLOBAL: "applications MUST NOT signal acceptance of Unsecured
; JWSs at a global level".
(push 1) (assert (std-none-global false)) (check-sat) (pop 1) ; not global: sat
(push 1) (assert (std-none-global true)) (check-sat) (pop 1) ; global: unsat
