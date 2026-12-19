// Package sealedkey seals Linux service credentials through the platform credential manager.
package sealedkey

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"os/exec"
	"runtime"
	"time"

	"github.com/YuanZhe-99/MyGo-Helper/fsutil"
)

// transform sends secrets over private pipes, never as arguments or diagnostic output.
func transform(ctx context.Context, mode, name string, data []byte) ([]byte, error) {
	if runtime.GOOS != "linux" || !fsutil.SafePathComponent(name) || len(data) == 0 || len(data) > 1<<20 {
		return nil, errors.New("unsupported credential input")
	}
	tool, err := fsutil.SystemBin("systemd-creds")
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, tool, mode, "--name="+name, "-", "-")
	cmd.Env = []string{"PATH=" + fsutil.TrustedPATH()}
	cmd.Stdin = bytes.NewReader(data)
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil || out.Len() == 0 {
		return nil, errors.New("system credential operation failed")
	}
	return out.Bytes(), nil
}

// Seal encodes a 32-byte key for systemd's default host and available TPM policy.
func Seal(ctx context.Context, name string, key []byte) ([]byte, error) {
	if len(key) != 32 {
		return nil, errors.New("invalid credential length")
	}
	raw := base64.StdEncoding.AppendEncode(nil, key)
	defer clear(raw)
	return transform(ctx, "encrypt", name, raw)
}

// Open unseals one named credential and checks its decoded length before use.
func Open(ctx context.Context, name string, sealed []byte) ([]byte, error) {
	raw, err := transform(ctx, "decrypt", name, sealed)
	if err != nil {
		return nil, err
	}
	defer clear(raw)
	b, err := base64.StdEncoding.AppendDecode(nil, bytes.TrimSpace(raw))
	if err != nil || len(b) != 32 {
		clear(b)
		return nil, errors.New("invalid sealed credential")
	}
	return b, nil
}
