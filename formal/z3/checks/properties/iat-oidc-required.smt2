; expect: unsat
; trace:checks GOJ-IAT OIDCC-IAT-REQUIRED
; GOJ-IAT narrows RFC7519-IAT-OPTIONAL to the requirement OIDCC-IAT-REQUIRED
; puts on the iat of an ID Token. Every Claims Set GATES accepts has iat, as if
; the JWT were an ID Token.
(declare-const anyClaims Claims)
(declare-const arbitraryClock Int)
(declare-const arbitraryAudience String)
(assert (gates-claims-accepted anyClaims arbitraryClock arbitraryAudience))
(assert (not (std-oidc-iat-required anyClaims true)))
(check-sat)
