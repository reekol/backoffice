package commands

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"go.laravel.com/console"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

// MakeAdminUser creates a user who may use the admin panel and adds their
// email to ADMIN_EMAILS in .env. It asks for what its options leave out:
//
//	go run . admin:make-user
//	go run . admin:make-user --name Ada --email ada@example.com --password secret123
//
// admin/cmd/install wrote it; it is yours to change.
type MakeAdminUser struct{ name, email, password string }

func (*MakeAdminUser) Name() string        { return "admin:make-user" }
func (*MakeAdminUser) Description() string { return "Create a user who may use the admin panel" }

func (m *MakeAdminUser) Flags(flags *flag.FlagSet) {
	flags.StringVar(&m.name, "name", "", "the user's `name`")
	flags.StringVar(&m.email, "email", "", "the user's `email` address")
	flags.StringVar(&m.password, "password", "", "the user's `password`, at least 8 characters (asked for, hidden, when left out)")
}

func (m *MakeAdminUser) Run(ctx context.Context, c *console.Console) error {
	var err error
	name, email, password := m.name, strings.TrimSpace(m.email), m.password
	if email == "" {
		email, err = c.Ask(ctx, "Email address", console.Required(), console.Validate(func(s string) error {
			if !strings.Contains(s, "@") {
				return errors.New("enter an email address")
			}
			return nil
		}))
		if err != nil {
			return err
		}
	}
	// An account that is there already keeps its password: it is only let in.
	taken, err := model.Query[models.User]().WhereEq("email", email).Limit(1).Get(ctx)
	if err != nil {
		// Most often the tables are not there yet.
		return fmt.Errorf("the users table cannot be read; has `go run . migrate` run? (%w)", err)
	}
	if len(taken) > 0 {
		// The panel compares letter for letter, a database perhaps not.
		email = taken[0].Email
		c.Info(email + " has an account already; its password is left as it was.")
	} else {
		if name == "" {
			if name, err = c.Ask(ctx, "Name", console.Required()); err != nil {
				return err
			}
		}
		if password == "" {
			password, err = c.Secret(ctx, "Password", console.Required(), console.Validate(func(s string) error {
				if len(s) < 8 {
					return errors.New("use at least 8 characters")
				}
				return nil
			}))
			if err != nil {
				return err
			}
		}
		if len(password) < 8 {
			return errors.New("the password needs at least 8 characters")
		}
		hashed, err := hash.Make(ctx, password)
		if err != nil {
			return err
		}
		u := models.User{Name: name, Email: email, Password: hashed}
		if err := model.Create(ctx, &u); err != nil {
			return err
		}
		c.Successf("Created %s.", email)
	}

	switch listed, err := addAdminEmail(".env", email); {
	case err != nil:
		c.Warn("Could not add the email to ADMIN_EMAILS in .env (" + err.Error() + "): add it yourself.")
	case listed:
		c.Line("Added to ADMIN_EMAILS in .env: restart the app if it is running.")
	}
	return nil
}

// addAdminEmail adds email to the ADMIN_EMAILS line of the env file at
// path, reporting false when it is listed already.
func addAdminEmail(path, email string) (bool, error) {
	text, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	lines := strings.Split(string(text), "\n")
	for i, line := range lines {
		key, value, ok := strings.Cut(strings.TrimSpace(line), "=")
		if !ok || strings.TrimSpace(key) != "ADMIN_EMAILS" {
			continue
		}
		var emails []string
		for _, e := range strings.Split(strings.Trim(strings.TrimSpace(value), `"'`), ",") {
			if e = strings.TrimSpace(e); e != "" {
				if e == email {
					return false, nil
				}
				emails = append(emails, e)
			}
		}
		lines[i] = "ADMIN_EMAILS=" + strings.Join(append(emails, email), ",")
		return true, os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0o644)
	}
	if len(text) > 0 && !strings.HasSuffix(string(text), "\n") {
		text = append(text, '\n')
	}
	return true, os.WriteFile(path, append(text, "ADMIN_EMAILS="+email+"\n"...), 0o644)
}
