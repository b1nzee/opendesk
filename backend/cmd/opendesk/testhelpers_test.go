package main

import (
	"context"

	"github.com/b1nzee/opendesk/backend/internal/setup"
)

type fakeInstaller struct {
	err      error
	calls    int
	received setup.InstallationRequest
}

func (f *fakeInstaller) Install(
	ctx context.Context,
	request setup.InstallationRequest,
) error {
	f.calls++
	f.received = request

	return f.err
}
