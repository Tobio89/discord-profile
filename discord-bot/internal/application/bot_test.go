package application

import (
	"discord-profile/discord-bot/internal/ports"
	"errors"
	"testing"
)

type fakeResponder struct {
	deferred bool
	edits    []string
}

func (f *fakeResponder) Defer(bool) error { f.deferred = true; return nil }
func (f *fakeResponder) Edit(c string) error {
	f.edits = append(f.edits, c)
	return nil
}

type fakeRPC struct {
	login  ports.LoginResponse
	signup ports.SignupResponse
	err    error
}

func (f *fakeRPC) Login(ports.LoginPayload) (ports.LoginResponse, error)    { return f.login, f.err }
func (f *fakeRPC) Signup(ports.SignupPayload) (ports.SignupResponse, error) { return f.signup, f.err }

type fakeGateway struct{ sent []string }

func (f *fakeGateway) SendMessage(_, c string) error             { f.sent = append(f.sent, c); return nil }
func (f *fakeGateway) RegisterCommands([]ports.CommandDef) error { return nil }

func run(rpc *fakeRPC, name string) *fakeResponder {
	r := &fakeResponder{}
	NewBotService(&fakeGateway{}, rpc, "chan").HandleCommand(ports.CommandRequest{Name: name, Responder: r})
	return r
}

func TestCommands(t *testing.T) {
	tests := []struct {
		name string
		cmd  string
		rpc  *fakeRPC
		want string
	}{
		{"login ok", "login", &fakeRPC{login: ports.LoginResponse{Success: true, URL: "http://x"}}, msgLoginLink + "http://x"},
		{"login unknown user", "login", &fakeRPC{}, msgNewUser},
		{"login rpc error", "login", &fakeRPC{err: errors.New("boom")}, msgError},
		{"signup ok", "create-profile", &fakeRPC{}, msgSignupOK},
		{"signup exists", "create-profile", &fakeRPC{signup: ports.SignupResponse{AlreadyExists: true}}, msgAlreadyExists},
		{"signup rpc error", "create-profile", &fakeRPC{err: errors.New("boom")}, msgError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := run(tt.rpc, tt.cmd)
			if !r.deferred || len(r.edits) != 1 || r.edits[0] != tt.want {
				t.Fatalf("deferred=%v edits=%v, want %q", r.deferred, r.edits, tt.want)
			}
		})
	}
}

func TestOnReadyAnnounces(t *testing.T) {
	g := &fakeGateway{}
	NewBotService(g, &fakeRPC{}, "chan").OnReady()
	if len(g.sent) != 1 || g.sent[0] != msgReady {
		t.Fatalf("sent=%v", g.sent)
	}
}
