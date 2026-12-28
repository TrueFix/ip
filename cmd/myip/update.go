//go:build !mips && !mipsle && !mips64 && !mips64le && !ppc64

package main

import (
	"context"
	"time"

	"github.com/TrueFix/myip/internal/config"
	"github.com/TrueFix/myip/internal/updater"
)

func updateDatabases(ctx context.Context) error {
	c, err := config.LoadUpdater()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Minute)
	defer cancel()
	u := updater.Updater{Dir: c.DataDir, Provider: c.Provider, ConfigFile: c.ConfigFile, AccountID: c.AccountID, LicenseKey: c.LicenseKey, IPInfoToken: c.IPInfoToken, SecurityLists: c.SecurityLists}
	return u.Run(ctx)
}
