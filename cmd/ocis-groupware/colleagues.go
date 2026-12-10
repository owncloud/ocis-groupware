package main

import (
	"context"
	"errors"
	"log/slog"
	"sync"

	"github.com/LukasHirt/groupkit/store"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/owncloud/ocis-groupware/internal/colleagues"
	"github.com/owncloud/ocis-groupware/internal/config"
	"github.com/owncloud/ocis-groupware/internal/directory"
)

// colleagueSource, when set by a test, replaces the LDAP directory as the
// source of the colleague book.
var colleagueSource colleagues.Source

// directorySettings maps the LDAP configuration onto the directory reader's
// settings, field by field.
func directorySettings(c config.LDAP) directory.Settings {
	return directory.Settings{
		URI:                  c.URI,
		CACert:               c.CACert,
		Insecure:             c.Insecure,
		BindDN:               c.BindDN,
		BindPassword:         c.BindPassword,
		UserBaseDN:           c.UserBaseDN,
		UserScope:            c.UserScope,
		UserFilter:           c.UserFilter,
		UserObjectClass:      c.UserObjectClass,
		UserIDAttribute:      c.UserIDAttribute,
		UserIDIsOctetString:  c.UserIDIsOctetString,
		UsernameAttribute:    c.UsernameAttribute,
		DisplayNameAttribute: c.DisplayNameAttribute,
		MailAttribute:        c.MailAttribute,
		UserTypeAttribute:    c.UserTypeAttribute,
		DisableUserMechanism: c.DisableUserMechanism,
		UserEnabledAttribute: c.UserEnabledAttribute,
		DisabledUsersGroupDN: c.DisabledUsersGroupDN,
		MultiInstance:        c.MultiInstance,
		InstanceID:           c.InstanceID,
		UserMemberAttribute:  c.UserMemberAttribute,
	}
}

// startColleagues builds the colleague book over st and, when the feature is
// on and a directory is configured, starts the sync in a goroutine that ends
// with ctx. The returned stop function cancels the sync and waits for it, so
// that the store can be closed afterwards. The service starts either way: a
// book that cannot be built is left off.
func startColleagues(ctx context.Context, cfg config.Config, st store.Store, reg prometheus.Registerer, logger *slog.Logger) (*colleagues.Book, func()) {
	off := func() (*colleagues.Book, func()) { return colleagues.NewBook(st, false), func() {} }
	if !cfg.Colleagues.Enabled {
		return off()
	}
	if !cfg.ColleaguesActive() {
		if cfg.LDAP.URI == "" {
			logger.Info("colleague book is off: no LDAP URI")
		} else {
			logger.Info("colleague book is off: no LDAP bind password")
		}
		return off()
	}
	src := colleagueSource
	if src == nil {
		r, err := directory.New(directorySettings(cfg.LDAP), logger)
		if err != nil {
			if errors.Is(err, directory.ErrMisconfigured) {
				logger.Error("colleague book is off: the directory settings are not usable", "error", err)
			} else {
				logger.Error("colleague book is off: could not set up the directory", "error", err)
			}
			return off()
		}
		src = colleagues.SourceFunc(func(ctx context.Context) ([]colleagues.Person, error) {
			users, err := r.Users(ctx)
			if err != nil {
				return nil, err
			}
			people := make([]colleagues.Person, 0, len(users))
			for _, u := range users {
				people = append(people, colleagues.Person{ID: u.ID, Username: u.Username, DisplayName: u.DisplayName, Mail: u.Mail})
			}
			return people, nil
		})
	}
	syncer, err := colleagues.NewSyncer(colleagues.SyncConfig{
		Store: st, Source: src, Email: cfg.Colleagues.Email,
		Interval: cfg.Colleagues.SyncInterval, Logger: logger, Registerer: reg,
	})
	if err != nil {
		logger.Error("colleague book is off: could not start the sync", "error", err)
		return off()
	}
	syncCtx, cancel := context.WithCancel(ctx)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		syncer.Run(syncCtx)
	}()
	return colleagues.NewBook(st, true), func() { cancel(); wg.Wait() }
}

// colleaguePurger refuses a purge only while the book is running.
func colleaguePurger(cfg config.Config, st store.Store) *colleagues.Purger {
	return colleagues.NewPurger(st, cfg.ColleaguesActive())
}
