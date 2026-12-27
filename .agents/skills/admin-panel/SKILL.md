---
name: admin-panel
description: Adds and changes admin panel screens (resources) in a Laravel for Go app that uses github.com/tungstengo/tungsten/admin. Use when asked to add a model to the admin panel, change its list columns, form fields, filters or actions, restrict who sees what, add dashboard widgets or pages, install an official plugin (queue monitor, system health, log viewer, backups, impersonation, calendar, AI assistants over MCP), or test admin screens.
---

# Admin panel for Laravel for Go

The panel lives at `/admin` (`ADMIN_PATH`). Each model it manages is a **resource**: a small Go type in the app's `panel/` package that embeds `admin.Base[T]` and describes the screens. The package does the database work (list, search, sort, paginate, create, update, delete) through `model.Query[T]`.

This skill is the short version. **The whole documentation comes with the installed version of the panel**, one Markdown file a topic, offline:

```sh
go list -m -f '{{.Dir}}' github.com/tungstengo/tungsten/admin   # then read docs/README.md there
```

`docs/README.md` lists the pages with a line on each (resources, tables, forms, filters-and-tabs, actions, detail-and-relations, dashboard, roles, tenancy, plugins and more); read the page on what you are building before writing it, and prefer it to the package's source code, which it explains. The same pages are at https://tungstengo.com/docs/ (all in one file: https://tungstengo.com/llms-full.txt), and the Go API at https://pkg.go.dev/github.com/tungstengo/tungsten/admin. Never invent a method: check it exists.

## Add a model to the panel

1. Generate a starting resource from the model struct, then review its guesses:

   ```sh
   laravel admin:resource Company        # reads models/, writes panel/companies.go
   ```

2. List it. With a `panel/panel.go` (the installer writes one), that is `Configure`:

   ```go
   c.Resources = []admin.Resource{Users{}, Companies{}, Categories{}}
   ```

   Without one, it is the `admin.New(func(c *admin.Config) { ... })` in `bootstrap/app.go`, as `panel.Companies{}`. Then run `go run . migrate`: the first File or Media field adds a table.

3. Every `BelongsTo` field, `BelongsTo` column and `BelongsTo` filter names another resource by its slug; that resource must be registered too.

## A resource

```go
type Companies struct{ admin.Base[models.Company] }

func (Companies) Meta() admin.Meta {
    return admin.Meta{Slug: "companies", Label: "Companies", Singular: "company", Icon: "building", DefaultSort: "-created_at"}
}

func (Companies) Table() []column.Column {            // required: the list
    return []column.Column{
        column.Image("logo"),
        column.Text("name").Sortable().Searchable(),
        column.BelongsTo("category_id", "categories"),
        column.Badge("published").Map(map[any]string{true: "Live", false: "Draft"}),
        column.Date("created_at").Since().Sortable(),
    }
}

func (Companies) Form() []field.Field {                // optional: without it the resource is read-only
    return []field.Field{
        field.Text("name").Required().Max(160),
        field.BelongsTo("category_id", "categories").Display("name").Required(),
        field.Select("city").Options(cities).Required(),
        field.Email("contact_email"),
        field.File("logo").Image().MaxKB(2048),
        field.Toggle("published"),
    }
}

func (Companies) Filters() []filter.Filter {           // optional
    return []filter.Filter{
        filter.Select("city").Options(cities),
        filter.Boolean("published").Labels("Live", "Draft"),
        filter.BelongsTo("category_id", "categories"),
        filter.DateRange("created_at"),
    }
}

func (Companies) Actions() []action.Action {           // optional; bulk delete is built in
    return []action.Action{
        action.Bulk("publish", "Publish").AlsoRow().Handle(publish),
    }
}
```

Rules that matter:

- **Names are database columns**, not Go field names: `category_id`, not `CategoryID`. A `db:"..."` tag on the model wins over the snake-case name. A struct field tagged `db:",embed"` stands for its own columns with a prefix (`Total Money` gives `total_amount`, `total_currency`), as Laravel for Go maps it.
- **Only columns in `Form()` are ever written.** Do not add a field for something users must not change.
- **Only `Sortable()` columns sort, only declared filters filter**; anything else in the query string is ignored.
- `field.Password` values are hashed with `hash.Make` and never sent back; an empty password on edit keeps the old one, also with `.Required()`, so one field serves both forms. In an action's or page's Form, `field.CurrentPassword("password")` asks for the signed-in user's own password: the panel checks it before Handle and passes it to nobody.
- Validation runs on the server. Rules: `Required`, `Min`, `Max` (characters for text, value for numbers), `Email`, `Regex`, `Unique(table, column)` (no other record has the value; give the column a unique index in its migration as well); `Select` values must be one of its options and `BelongsTo` ids must exist in the related resource's scope. Errors come back as `422` with rule codes; the frontend writes the message.
- Actions come in three kinds: `action.Bulk` (selected rows; `.AlsoRow()` puts it in each row's menu too), `action.Row` (one record) and `action.Header` (a button above the list, no records). `.Confirm()` asks first.
- An action may ask for input first: `action.Bulk("move", "Move").Form(field.BelongsTo("category_id", "categories").Required()).Handle(func(r *web.Request, in action.Input) (action.Result, error) { ... })`; the values (`in.Values.String("x")`, `.Float`, `.Bool`, `.Time` for a Date or DateTime; a BelongsTo's id is a string) pass the fields' rules before the handler runs. An action without `Handle` is a startup error.
- `.VisibleTo(func(r *web.Request) bool)` on a column hides the value from users it does not allow, in every response and write, the form's field of the same name included. On a field alone it only keeps them from changing the value: its column still shows it. Prefer it to leaving a column out of the form "by hand".
- An action handler gets the request and an `action.Input`: the selected records' ids (typed like the model's id; nil for a header action) and the form's values. It returns an `action.Result`:

  ```go
  func publish(r *web.Request, in action.Input) (action.Result, error) {
      n, err := model.Query[models.Company]().WhereIn("id", in.IDs).Update(r, db.Values{"published": true})
      return action.Message("%d published", n), err
  }
  ```

  `action.Redirect("/orders/7")` sends the browser to a path on this site instead of showing a message (another site is ignored). `action.Result{Message: "...", Reveal: key}` shows a secret the action made once, in a dialog with a copy button; the panel keeps it nowhere. `Note` is a line under it, such as where the key goes. Refuse with `auth.Deny("...")`: the user sees that message. Refuse one field of the form with `action.Invalid("arrival", "No room is free on these nights.")`: the form stays open with the words under it. A link opens a header action's form filled in: `/admin/r/orders?action=new&action.customer_id=7` (it never runs it). `.FromRecord()` opens a row action's form with the record's values, by column name; a `ReadOnly()` field shows one and never reaches the handler. `.When("status", "draft")` offers an action only on records whose column holds a value, and the server refuses it elsewhere. `""` stands for an empty column: `.When("closed_at", "")` while it is empty, `.WhenNot("closed_at", "")` once it holds something. `.VisibleTo(isManager)` offers it only to users the function allows, and answers others 404; any other error is logged and the user sees a general failure.

## Layout, detail pages and more

- Basic fields besides those above: `field.Textarea`, `field.Number`, `field.Date`, `field.DateTime`, `field.Hidden` (written, not shown). Columns: `column.Boolean`, `column.Color`, `column.Markdown`, `column.RichText`.
- Group a form with `field.Section("Contact")`; every field after it, up to the next Section, belongs to it. `.Half()` puts two fields side by side. `field.Tab("General")` splits the form into tabs and `field.Step("Details")` into a wizard (one step at a time, saved on the last); a detail page groups its columns with `column.Section("Contact").Columns(3)`.
- `field.Repeater("lines").Schema(field.Text("name"), field.Number("qty")).ItemLabel("name")` keeps a list of items as JSON in a text column; `column.Repeater("lines")` shows them.
- Many-to-many: `field.BelongsToMany("amenities", "amenities").Through("amenity_company", "company_id", "amenity_id")` picks rows of another resource; the links live only in the pivot table (no model field). `column.BelongsToMany` with the same `Through` shows them as chips. Saving replaces the links the user can see, in one transaction.
- Richer fields: `field.Radio`, `field.Tags` (stored as "a, b"), `field.Markdown`, `field.Color` ("#rrggbb"), `field.Slug("slug", "name")` (filled from name on create).
- A record's page shows `Detail() []column.Column` (default: the table's columns) and the lists of `Relations()`:

  ```go
  func (Categories) Relations() []admin.Relation {
      return []admin.Relation{admin.HasMany("companies", "category_id").Label("Companies")}
  }
  ```

- Field options: `.Default("Ankara")` fills the create form; `.ReadOnly()` shows a value the panel never writes; `.VisibleWhen("delivery", true)` shows a field only while another holds one of the values (hidden fields are neither checked nor written); `.OnlyOnCreate()` / `.OnlyOnEdit()`.
- Words around a field: `.Help("Shown on the invoice")` is a line under it, `.Placeholder("+90 ...")` the grey text inside it, `.AddLabel("Add a line")` the button of a Repeater or KeyValue. `.MinItems(1)` and `.MaxItems(5)` limit how many a list field takes (Tags, CheckboxList, KeyValue, BelongsToMany, Repeater). `.Span(2)` lets a field, or a value on a record's page, take two of its section's columns.
- Columns: `.HiddenByDefault()` leaves one out of the list until a user shows it in the Columns menu; `.Help("...")` explains it. `.Component("stars")` on a field or a column draws it with your own React component (`Scripts` below).
- Actions: `.Destructive()` draws one in red, for what cannot be taken back; `.InTrash()` offers one in the trash instead of the list (the resource needs `SoftDeletes`).
- `field.KeyValue("hours").Keys("Monday", "Tuesday").Labels("Day", "Hours")` stores ordered pairs as JSON text in a string column; `column.KeyValue` shows them.
- List tabs with counts:

  ```go
  func (Companies) Tabs() []admin.Tab {
      return []admin.Tab{admin.NewTab("live", "Live").Where("published", true), admin.NewTab("no_logo", "No logo").WhereNull("logo")}
  }
  ```

  A tab's other rules: `.WhereNot`, `.WhereNotNull`, `.WhereLt`, `.WhereLe`, `.WhereGe`; several on one tab must all hold. Tab rules must name model columns (checked at startup). More filters: `filter.NumberRange("employees")` (over a `Money` column it takes amounts, 12.50, not cents), `filter.Text("phone")`.
- `Meta{Import: true}` adds CSV import: the header names form fields by name or label, every row goes through the form's rules and `Can`, and one bad row imports nothing. Cells may hold a BelongsTo's label instead of its id.
- `column.Number("price").Sum().Avg()` adds totals under the table, over every page of the filtered list.
- Money: `field.Money("price").Currency("EUR").Min(0)` with `column.Money("price").Currency("EUR")`. The model field must be an integer (`int64`, cents): the panel stores minor units and refuses to start on a float. Through the JSON API a number is cents and a string is an amount ("12.50"); `Min`/`Max` are in whole amounts. `column.Money(...).Whole()` shows whole amounts ("€25,000") where cents say nothing. A model that keeps exact amounts in a `numeric.Decimal` uses `field.Number` and `column.Number` instead.
- `field.Time("opens_at")` stores "09:30" in a string column. `field.CheckboxList("payments").Options(...)` stores the picked values as a JSON array in a text column; show it with `column.Tags("payments").Map(...)` for labels.
- `field.File("photos").Image().Multiple(8)` is a gallery (a JSON array of paths in a text column; `column.Image` shows the first). `field.RichText("body")` is a formatting editor; the panel keeps only safe tags, on save and on display.
- Panel pages and per-user features in `admin.Config`: `Profile = admin.Profile[models.User]()`; `Settings = []field.Field{...}` (+ `CanSettings`), read in the app with `admin.Setting(ctx, "name")` / `admin.SettingString(ctx, "name", fallback)`; `Notifications = true` and `admin.Notify(ctx, userID, admin.Notification{Title: "...", URL: "/admin/r/..."})`; `SavedViews = true`. All but `Profile` add a migration: run `migrate`.
- `column.Toggle("published")` is a switch in each row; it needs a `field.Toggle` of the same name in the form.
- `column.Text("phone").Editable()` (also Number, Money, Select) edits the value in the table: click, Enter saves, Escape cancels. It saves through the form field of the same name, with its rules and `Can(OpUpdate)`; the app refuses to start if that field is missing, read-only, conditional or create-only.
- The list's download button offers CSV and Excel (`/api/r/{resource}/export?format=xlsx`); both follow the list's filters, search, sort and visible columns, and need `OpExport`.
- `Meta{Deletable: true}` offers Delete on a resource without a `Form` (a log, messages from a site), which is read-only otherwise. One with a `Form` has Delete already.
- `Meta{SoftDeletes: true}` keeps deleted records in a trash. The model needs `DeletedAt *time.Time` and the table `table.SoftDeletes()`. Index such a table for its list. On SQLite and MySQL: pairs that start with `deleted_at` (`table.Index("deleted_at", "created_at")`, one per sortable column and filter). On PostgreSQL: the sort column first (`table.Index("created_at", "id", "deleted_at")`), `deleted_at` first only for filters. Never `deleted_at` alone: that one makes SQLite sort the whole table on every page. Before a record goes to the trash the model's `Deleting` hook is asked whether it may, and what the hook writes to the database is rolled back; a hook that does something else, such as deleting a file, returns nil when `admin.Trashing(ctx)`.
- `Meta{Group: "Directory"}` puts the resource under a menu heading; `Meta{Search: []string{"email"}}` adds columns to the search box besides `Searchable` ones.
- Panel-wide settings in `admin.Config`, most also set from `.env`: `Brand` (ADMIN_BRAND), `Logo` (ADMIN_LOGO; a path in `public/` or an https URL) and `LogoDark`, `Color` (ADMIN_COLOR), `Favicon`, `Locale` ("en", "ar", "de", "es", "fr", "pt-BR", "tr" or "auto"; ADMIN_LOCALE; an app cannot add another; without it the panel follows APP_LOCALE, and `lang.Get(r, …)` in your own code is in the user's language), `UploadQuotaMB` (per user per day; default 500), `AdminEmails` (ADMIN_EMAILS, for a `CanAccess` that checks it), `ImageSources` (where images may load from), `Scripts` (your own React components, registered with `window.Admin.register`), `CSP` (replace the strict Content-Security-Policy, only for assets on a CDN). `DemoAccounts` prints sign-in details on the login page: only for a public demo, never a real app. A demo account's own profile, two-factor sign-in and reset links are refused (known by the panel's sign-in, or by the email `Config.User` reports); a plugin checks `admin.IsDemoAccount(r)` before something a shared account should not do.
- Dashboard numbers and charts go in `admin.Config.Widgets`. Prefer `widget.Count("Companies", "companies")` and `widget.CountPerDay("New companies", "companies", "created_at", 30)`: they take a resource's slug and count only what that user's list shows (its `Query`, tenant and `Can`, trashed rows left out), and users who may not view the resource do not get them. `widget.TableCount` / `widget.TableCountPerDay` take a table name and count every row of it: use them only with `.VisibleTo(...)` for people who may see the whole table. Your own: `widget.NewStat` / `widget.Line` / `widget.Bar` with a function, or `widget.Custom` drawn by your own React component; `.Description("...")` puts a line under any of them, and `.DownIsGood()` on a stat colours a fall green (complaints, returns). Below the widgets come each resource's five latest records; `HideLatestRecords: true` in `admin.Config` leaves them out. A custom field, column or widget component should read only the keys the docs list as stable (custom-components: `type`, `name`, `label`, `options`, `rules`, `currency`, `component` and a few more); the rest of those objects may change in any release. A chart is one series (`Values`) or up to six named ones (`Series: []widget.Series{{Name, Values}}`), each with a value per label.
- `admin.Config.ActivityLog = true` records every write made in the panel (it adds a migration: run `migrate`). Each user reads the entries about records they may see. `c.ActivityAccess = func(r *web.Request) admin.ActivityAccess {...}` decides who reads it: `admin.ActivityNone` (this user reads none of it; the zero value), `admin.ActivitySeen` (as without the function) or `admin.ActivityAll` (also about records that were deleted for good; still not about a record the user's own `Query` or `Can` keeps from them).
- `admin.Config.IdleTimeout = 15 * time.Minute` (or `ADMIN_IDLE_MINUTES=15`) signs a user out of the browser after that long without using the panel; the bell's polls do not count, "Keep me signed in" is hidden, and since panel and app share one session the app is signed out too. Without it, `SESSION_LIFETIME` decides.
- Every write made in the panel dispatches `admin.RecordChanged` (log on or off): `Resource`, `RecordID`, `Title`, `Action` (`created`, `updated`, `deleted`, `restored`, `force_deleted`, `imported` or an action's name), `UserID`, `Changes` (an update's fields, `admin.Change{From, To}`) and `Values` (what a create, an import or an action's form wrote); passwords masked. Listen with `laravel.Listen` in `listeners.All`, or `r.App().Listeners(...)` in a plugin. Moving to the trash and restoring dispatch no `model.*` events, only this one.

## Who sees what

- `admin.Config.CanAccess` guards the whole panel. Without it every request is denied.
- `Query` narrows everything the panel does for a resource, including opening a record by id (rows outside the scope answer 404):

  ```go
  func (Companies) Query(r *web.Request, q *model.Builder[models.Company]) *model.Builder[models.Company] {
      return q.WhereEq("owner_id", models.CurrentUser(r).ID)
  }
  ```

- `Can` allows or denies each operation; `record` is nil for questions about the resource as a whole (list it, create one at all). `Table`, `Form`, `Tabs`, `Actions` and the like get no request and also run at startup: use `time.Now()` there, never `date.Now`. Denying `admin.OpView` with a nil record hides the resource from the menu, and its names from pickers and columns. To leave only the menu, give the resource `func (OrderLines) InMenu(r *web.Request) bool { return false }`: pickers, relations, search and its own address keep working. The operations are `OpView`, `OpCreate`, `OpUpdate`, `OpDelete`, `OpRestore`, `OpForceDelete`, `OpExport`, `OpImport` and `OpAction` (`admin.ActionName(r)` names the action). Write `Can` as an allow list: a `switch` that denies by default does not let a new operation through. Its signature is checked at startup; a wrong one (record by value, a pointer receiver on a value resource) stops the app with the expected signature.

  ```go
  func (Companies) Can(r *web.Request, op admin.Op, c *models.Company) error {
      if op == admin.OpDelete && c != nil && c.Published {
          return auth.Deny("Unpublish the company first.")
      }
      return nil
  }
  ```

  Before a save `Can` is asked again about the record as it would be saved, a new one too. The model's `Creating`, `Updating` and `Deleting` hooks run on every write of the panel, in its transaction. To refuse one value of it, return `action.Invalid("ends_at", "The end comes after the start.")`: the message shows under that field, in the form, the list and an import. A model's hook does the same with `&web.InputError{Fields: validation.Errors{{Field: "ends_at", Messages: []string{"..."}}}}`.

## Pages, roles, tenants, plugins

- **Own pages:** `c.Pages = []page.Page{page.New("reports", "Reports").Icon("chart").Can(onlyAdmins).Blocks(...)}` at `{path}/p/{slug}`. Blocks: `page.Markdown`, `page.MarkdownFunc`, `page.Widgets(...)`, `page.Table(label, rowsFn).With(column...)`, `page.Form(name, label, handler).With(field...).Submit("Run").Confirm()`; `.Half()` puts two side by side, `.Description("...")` puts a line under a page's or a block's title, `.EmptyText("...")` is what a table without rows says. A form's handler has the action signature, `func(r *web.Request, in action.Input) (action.Result, error)`, and its values pass the fields' rules first.
- **Roles:** `c.Roles = &admin.Roles{Of: func(r) []string { return the user's roles }, Super: "admin", List: []admin.Role{{Name: "editor", Label: "Editor", Grant: []string{"companies:view", "companies:update"}}}}`. Grants are `resource:op` (`view`, `create`, `update`, `delete`, `restore`, `force_delete`, `export`, `import`, `action`); the Super role edits the matrix in the panel and is never limited by it. With Roles on, a page without `Can` and settings without `CanSettings` are Super-only. A resource's own `Can` still applies on top of the matrix. A user with several roles may do what any of them grants (the matrix only grants); one of them Super makes them Super.
- **Tenants:** `c.Tenancy = &admin.Tenancy{Column: "team_id", Of: func(r) []admin.Tenant {...}}` (`Label: "Team"` names the picker). Every resource whose model has the column is narrowed to the current tenant everywhere (lists, counts, search, export, pickers, record by id); new records get it; the user switches in the menu. Your own handlers, widgets and pages read `admin.CurrentTenant(r)` and narrow their own queries.
- **Accounts:** `c.TwoFactor = admin.TwoFactor[models.User]()` (authenticator codes on the user's Security page, recovery codes), `c.PasswordReset = admin.PasswordReset[models.User]()` (the model needs a `MailAddress` method), `c.Profile = admin.Profile[models.User]()`. Two-factor adds a migration: run `migrate`.
- **Widgets that cost:** `widget.NewStat(...).CacheFor(time.Minute)` keeps a widget's value per user (and tenant) for that long; without it a widget in Go, the ready-made counting ones included, is computed on every dashboard load, so give it to those over large tables. With Roles on, a widget without `VisibleTo` is the Super role's; `.VisibleTo(admin.CanView("orders"))` shows it to whoever may view orders.
- **Official plugins:** check these before writing your own. Each is `go get` + one line in `c.Plugins`, then `go run . migrate` (backup and impersonate keep no tables):

  ```go
  // go get github.com/tungstengo/tungsten/plugins/queue (and health, logs, backup, impersonate, calendar, mcp)
  c.Plugins = []admin.Plugin{
      queuepanel.New(),                          // jobs, failed jobs with Retry, scheduler runs
      health.New(),                              // checks: database, cache, disk, queue, scheduler, production settings
      logs.New(),                                // the app's warnings and errors, kept 14 days (needs the scheduler)
      backup.New(),                              // daily database backups to download, for the Super role; without roles nobody may until .Can(func(*web.Request) error) says who
      Impersonate,                               // var Impersonate = impersonate.New[models.User]()
  }
  func (Users) Actions() []action.Action { return []action.Action{Impersonate.Action()} } // "Sign in as"
  ```

  `health.New().Skip("queue", "scheduler")` for an app with no worker or scheduler; `impersonate.New[models.User]().Allow(func(r *web.Request, target *models.User) error {...})` decides who may sign in as whom; without it the Super role may, and in a panel without roles nobody. `calendar.New().Show("reservations", "arrival").Until("departure").Title("guest_id").Tone("status", map[string]string{"cancelled": "danger"})` shows dated records by month, week or list. `mcp.New[models.User]().Resources("orders")` lets each user connect an AI assistant that reads those resources as they do, never writes (`.Can(func(*web.Request) error)` says who may, `.Users(finder)` gives it the app's own user finder); name only resources the owner agrees to send to the assistant's company. Each plugin's README (github.com/tungstengo/tungsten/tree/main/plugins/<name>) has its options.
- **Writing a plugin:** a Go package with `Name() string` and `Register(r *admin.Registry) error`; the app adds it with `c.Plugins = []admin.Plugin{blog.New()}`. Through the Registry it adds `Resources`, `Pages`, `Widgets`, `Settings` (named `<plugin>_...`), `Migrations`, `Routes` (mounted at `{path}/plugins/{name}/`, behind the panel's sign-in), `ClientRoutes(signIn, ...)` (the same address for programs, with a sign-in middleware the plugin writes such as `auth.Via`; no session or cookie, `admin.InTenant(r, id)` names the tenant), `Assets`/`Script`, `Themes`, a `Banner` above every page, `Path()` for the panel's path, `Check` for a startup check once every resource is known (with `ListColumns(slug)` inside it), and `App()` for the app's listeners, scheduled tasks and commands. A page or endpoint only the Super role should use takes `admin.Super` as its rule. `admin.IsSuper(r)` tells whether roles are on and the user has that role; `admin.Behind(r)` names the admin who is signed in as this user, "" otherwise: refuse there what only the user themselves should do. A plugin that shows a resource's records another way reads them with `admin.Rows(r, slug, admin.RowsQuery{Columns, Where, Search, Sort, Limit, Page, Text})`, which applies the resource's roles, `Can`, `Query`, tenant and hidden columns (`Text: true` adds each value as people read it: an amount in `set.Data` is in minor units; a condition is `admin.Where{Column, Op, Value}` with the stored value, or with `Text` for `Value` as people write it: `12.50`, `2026-12-24` for the whole day, a badge's label), one record's page with `admin.Record(r, slug, id)`, figures the database works out with `admin.Totals(r, slug, admin.TotalsQuery{Totals: []admin.Total{{Func: "sum", Column: "price"}}, By, Every, Where, Search, Sort, Limit})` (`sum`, `avg`, `min`, `max` and the count, for each value of the column `By`; a column of dates needs `Every`: `day`, `week`, `month`, `year`), and `admin.AboutResource(r, slug)` for its label, its columns, whether the user may create one and its form's fields; its script gets `window.Admin.request`, `navigate`, `notify` and `path` (version 2). Two parts claiming one name stop the app, naming both owners.
- **Reacting to writes:** every write made in the panel dispatches `admin.RecordChanged{Resource, RecordID, Action, UserID}` after its transaction commits; listen with `laravel.Listen(func(ctx context.Context, e admin.RecordChanged) error {...})` to reindex search, clear a cache or notify someone.

## When something goes wrong

- **The app refuses to start with an `admin:` error:** the message names the resource and what is wrong (a column the model lacks, in a table, form, filter, tab, `DefaultSort`, `Search` or widget; a `BelongsTo` to an unregistered slug; a `HasMany` by a column the related model lacks; `Sortable` or `Searchable` on links, media or shared tags; a wrong `Can` signature, or a method such as `Scope` or `CanEdit` where the panel calls `Query` or `Can`). Fix what it says; these checks run at startup on purpose.
- **"The admin panel is locked: set admin.Config.CanAccess":** the panel is closed until `CanAccess` says who may use it.
- **"This account cannot use the admin panel":** `CanAccess` refused the user; an installed app lets in only the emails in `ADMIN_EMAILS` (`.env`).
- **"The panel needs a signed-in user":** add `auth.Session[models.User]{}` to the web middleware group in `bootstrap/app.go`, after `StartSession`.
- **A table or column is missing:** a feature that keeps data (activity log, notifications, file uploads, media, tags, a plugin) adds a migration; run `go run . migrate`. `go run . admin:doctor` (`--json` for a machine) names every migration that has not run, every model field its table lacks, and every table or column a `Unique` rule, a pivot or a `TableCount` widget names that the database lacks, and warns of a resource without `SoftDeletes` whose model has `deleted_at`; run it after a migration or a model change.
- More: https://tungstengo.com/docs/troubleshooting/

## Installing into an app

- After upgrading the panel, refresh this file with `laravel admin:skills --force`; the installer never overwrites an existing copy.

- In an app without the panel, from its root: `go get github.com/tungstengo/tungsten/admin@latest`, then `go run github.com/tungstengo/tungsten/admin/cmd/install` (`--sqlite` when there is no PostgreSQL; other projects are also called Tungsten, so use this path), then `go run . migrate` and `go run . admin:doctor`. The account is the developer's to make: ask them to run `go run . admin:make-user` in their own terminal (it asks for a name, an email and a password, and adds the email to `ADMIN_EMAILS`); never make up a password. It writes `panel/` and edits `bootstrap/app.go`; rerunning changes nothing. A model added later gets its resource with `laravel admin:resource Name` and a line in `panel.Configure`.

## Media

- `field.Media("photos").Image().Multiple(8).Disk("public")` attaches files with no model column; `column.Media("photos")` shows them. Prefer it to `field.File(...).Multiple(n)` when files need alt text, thumbnails or more than a handful. Run `migrate` after adding the first one. Uploads are capped at 10 MB unless `MaxKB(n)` says otherwise; CSV import leaves Media fields out.
- A file on the `public` disk opens for whoever has its address, signed in or not. For a scan, a contract or anything only some may see, add `.Private()` to the `File` or `Media` field: its files go on the `local` disk (or the private one `.Disk` names) and the panel opens each only for users who may see the record. Such a `MediaItem` has no `URL`: in your own pages check the reader, then `web.DiskFile(storage.Use(it.Disk), it.Path)`.
- A save attaches only files the same user uploaded through `/api/upload` for that field (the name is signed), each once. Do not build paths yourself in a client; to attach files from code, use `admin.AddMedia`.
- Read files in app code with `admin.MediaOf(ctx, "products", id, "photos")`; attach existing files (seeders, imports) with `admin.AddMedia(ctx, admin.NewMedia{Resource: "products", RecordID: id, Collection: "photos", Disk: "public", Path: p, Alt: "..."})`.

## User dashboards

- `c.Dashboards = true` lets users build and share their own dashboards from the resources; nothing to declare. Only Table columns the user sees can be measured (Number/Money), dated (Date) or grouped (Text, Badge, BelongsTo, Boolean). Run `migrate`. A seeder gives a new app one with `admin.CreateDashboard(ctx, userID, admin.Dashboard{Name: "Overview", Shared: true, Widgets: []admin.DashboardWidget{{ID: "n", Label: "Orders", Type: "stat", Resource: "orders", Metric: "count"}}})`.

## Translations

- Labels in the user's language: write them in English and put the translation in the app's `lang/tr.json`, the label as the key (`"Price": "Fiyat"`). `laravel admin:lang tr` adds every label of the panel to that file, with empty translations to fill in; run it again after adding fields. Never call `lang.Get` in `Label(...)`: a resource's methods have no request. In a widget, an action or a page's function do: `action.Result{Message: lang.Choice(r, n, "Moved :count order.", "Moved :count orders.")}`, not `action.Message`, whose text is a format.
- `c.ContentLocales = []string{"en", "tr"}` (default first) and `field.Text("name").Translatable()` (Text, Textarea, Markdown, RichText): the column keeps JSON per language. Read it with `admin.Translation(value, "tr", "en")`, never by parsing the JSON yourself. Columns need no change.

## Shared tags

- `field.Tags("topics").Shared()` + `column.Tags("topics").Shared()` + `filter.Tags("topics")`: tags kept by the panel (no column), suggested while typing, filterable. `admin.TagsOf(ctx, "products", id, "topics")` reads them in your code; the last argument is the pool, the field's name unless `Shared("name")` gives another. Use `field.Tags` without `Shared` for a plain "a, b" column. Run `migrate` after adding the first one.

## Themes

- Users pick theme, mode (system, light, dark) and density (comfortable, compact) at `{path}/appearance`; it is kept in their browser. `c.Theme` and `c.Density` are the starting values: built-in `classic`, `slate`, `contrast`.
- A new theme is a CSS file under `[data-theme='name']` that sets tokens with `light-dark(light, dark)`: `--color-canvas`, `--color-surface`, `--color-ink`, `--color-accent` (see `admin.Theme`), `--radius-md/lg/xl`, `--font-heading`. Register it with `c.Themes = []admin.Theme{{Name, Label, Stylesheet: "/css/x.css"}}` (served by the app) or a plugin's `r.Themes(...)` with a file of its `r.Assets`. Never change layout in a theme.
- Give status badges meaning: `column.Badge("status").Tones(map[any]string{"active": "positive", "draft": "neutral", "archived": "warning"})`. Tones: neutral, accent, positive, warning, danger.

## Testing a resource

Use the app's `tests.New(t)` client, signed in as a user `CanAccess` lets in, against the panel's JSON API, which is what the UI calls. With the installer's rule that is an email in `ADMIN_EMAILS`; set it in the test, as CI has no `.env`:

```go
client := tests.New(t, laraveltest.Env(map[string]string{"ADMIN_EMAILS": "admin@example.com"}), laraveltest.FakeDisk("public"))
user := client.Create(factories.User, func(u *models.User) { u.Email = "admin@example.com" })
client = client.ActingAs(&user)

client.GetJSON("/admin/api/r/companies?filter[city]=Ankara").AssertOK().AssertJSONPath("total", 3)
client.PostJSON("/admin/api/r/companies", map[string]any{"name": ""}).
    AssertUnprocessable().AssertJSONPath("errors.name.0.rule", "required")
client.PostJSON("/admin/api/r/companies/actions/publish", map[string]any{"ids": []any{1, 2}}).AssertOK()
```

A range filter takes two parameters: `filter[created_at][from]=2027-01-01&filter[created_at][to]=2027-01-31`, `filter[price][min]=10&filter[price][max]=50`. `trashed=1` lists the trash. A filter written another way is left out without an error, so assert on a `total` that the filter changes.

Endpoints: `GET /api/r/{resource}/counts`, `POST /api/r/{resource}/import[?dry_run=1]` (multipart `file`), `GET /api/schema`, `GET /api/dashboard`, `GET|POST /api/r/{resource}`, `GET|PATCH|DELETE /api/r/{resource}/{id}`, `POST /api/r/{resource}/actions/{action}`, `GET /api/r/{resource}/options/{field}?q=`, `POST /api/upload?resource=&field=` (multipart `file`; answers `path`, the value to save in the field). Outside a test client, `POST /api/login` takes `email` and `password`, and every write needs the `X-CSRF-TOKEN` header: the `csrf-token` meta tag of any panel page.
