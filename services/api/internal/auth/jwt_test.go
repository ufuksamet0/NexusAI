package auth

import (
	"testing"
	"time"
)

func TestJWTIssueValidate(t *testing.T) {
	tok, err := IssueJWT("s3cret", "u1", "member", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	c, err := ValidateJWT("s3cret", tok)
	if err != nil {
		t.Fatal(err)
	}
	if c.Sub != "u1" || c.Role != "member" {
		t.Fatalf("bad claims %+v", c)
	}
}

func TestJWTExpired(t *testing.T) {
	tok, _ := IssueJWT("s", "u", "member", -time.Hour)
	if _, err := ValidateJWT("s", tok); err == nil {
		t.Fatal("expected expired")
	}
}

func TestJWTBadSecret(t *testing.T) {
	tok, _ := IssueJWT("a", "u", "member", time.Hour)
	if _, err := ValidateJWT("b", tok); err == nil {
		t.Fatal("expected bad signature")
	}
}

func TestRoleScopes(t *testing.T) {
	if len(RoleScopes("owner")) != 2 || len(RoleScopes("member")) != 1 || len(RoleScopes("viewer")) != 0 {
		t.Fatal("bad scopes")
	}
}
