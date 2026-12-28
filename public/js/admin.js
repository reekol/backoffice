// Custom fields for the Tungsten admin panel.
(() => {
    // Keep the login form clean; the brand mark and name are not needed there.
    const loginBrandStyle = document.createElement("style");
    loginBrandStyle.textContent = "main:has(#login-email) > div > div:first-child { display: none !important; }";
    document.head.appendChild(loginBrandStyle);

    const { h, register } = window.Admin;

    function JsonEditor({ id, value, onChange, onBlur, invalid, describedBy }) {
        const text = value == null ? "" : String(value);
        let parseError = null;
        if (text.trim() !== "") {
            try { JSON.parse(text); }
            catch (error) { parseError = error instanceof Error ? error.message : "Invalid JSON"; }
        } else {
            parseError = "JSON is empty";
        }

        const format = (compact) => {
            try {
                const parsed = JSON.parse(text);
                onChange(JSON.stringify(parsed, null, compact ? 0 : 2));
            } catch (error) {
                // Keep invalid text intact; the validation message explains why.
            }
        };

        const buttonStyle = {
            border: "1px solid var(--color-line)",
            borderRadius: "6px",
            padding: "4px 9px",
            fontSize: "12px",
            color: "var(--color-ink-muted)",
            background: "var(--color-surface)",
        };

        return h("div", { className: "w-full min-w-0" },
            h("div", { className: "mb-2 flex flex-wrap items-center gap-2" },
                h("button", { type: "button", style: buttonStyle, onClick: () => format(false), disabled: !!parseError }, "Format"),
                h("button", { type: "button", style: buttonStyle, onClick: () => format(true), disabled: !!parseError }, "Minify"),
                h("span", {
                    role: "status",
                    style: { marginInlineStart: "auto", fontSize: "12px", color: parseError ? "var(--color-danger)" : "var(--color-success, var(--color-accent))" }
                }, parseError ? "Invalid JSON" : "Valid JSON")
            ),
            h("textarea", {
                id,
                value: text,
                spellCheck: false,
                autoCapitalize: "off",
                autoCorrect: "off",
                autoComplete: "off",
                "aria-invalid": !!invalid || !!parseError || undefined,
                "aria-describedby": describedBy,
                onChange: (event) => onChange(event.target.value),
                onBlur,
                onKeyDown: (event) => {
                    if (event.key === "Tab") {
                        event.preventDefault();
                        const input = event.currentTarget;
                        const start = input.selectionStart;
                        const end = input.selectionEnd;
                        const next = text.slice(0, start) + "  " + text.slice(end);
                        onChange(next);
                        requestAnimationFrame(() => {
                            input.selectionStart = input.selectionEnd = start + 2;
                        });
                    }
                },
                className: "w-full rounded-md border border-line-strong bg-surface-sunken px-3 py-2 font-mono text-[13px] leading-5 text-ink focus:border-accent focus:outline-none focus:ring-2 focus:ring-accent/50",
                style: { minHeight: "280px", resize: "vertical", tabSize: 2, whiteSpace: "pre", overflow: "auto" }
            }),
            parseError && h("p", { className: "mt-1.5 text-xs text-danger", style: { overflowWrap: "anywhere" } }, parseError)
        );
    }

    register("field", "json-editor", JsonEditor);

    function PermissionMatrix({ id, field, value, onChange, invalid, describedBy }) {
        const options = Array.isArray(field && field.options) ? field.options : [];
        let selected = [];
        if (Array.isArray(value)) selected = value;
        else if (typeof value === "string" && value.trim()) {
            try { selected = JSON.parse(value); } catch (_) { selected = []; }
        }
        const selectedSet = new Set(selected);
        const operations = ["access", "view", "create", "update", "delete", "restore", "force_delete", "export", "import", "action"];
        const resources = [];
        const labels = {};
        for (const option of options) {
            const value = String(option.value || "");
            const split = value.split(":");
            if (split.length !== 2) continue;
            const resource = split[0];
            if (!resources.includes(resource)) resources.push(resource);
            labels[resource] = String(option.label || resource).split(" — ")[0];
        }
        const toggle = (permission, checked) => toggleMany([permission], checked);
        const toggleMany = (permissions, checked) => {
            const next = new Set(selectedSet);
            for (const permission of permissions) {
                if (checked) next.add(permission);
                else next.delete(permission);
            }
            onChange(options.map((option) => String(option.value)).filter((key) => next.has(key)));
        };
        const thStyle = { padding: "8px 10px", color: "var(--color-ink-muted)", fontSize: "12px", fontWeight: 600, textAlign: "center", whiteSpace: "nowrap" };
        const tdStyle = { padding: "9px 10px", borderTop: "1px solid var(--color-line)", textAlign: "center" };
        return h("div", { id, className: "w-full overflow-x-auto", "aria-invalid": invalid || undefined, "aria-describedby": describedBy },
            h("table", { className: "w-full text-sm", style: { borderCollapse: "collapse", minWidth: "720px" } },
                h("thead", null, h("tr", null,
                    h("th", { style: Object.assign({}, thStyle, { textAlign: "left" }) }, "Resource"),
                    ...operations.map((op) => h("th", { key: op, style: thStyle }, op.replace("_", " ")))
                )),
                h("tbody", null, resources.map((resource) => {
                    const keys = options.map((option) => String(option.value)).filter((key) => key.startsWith(resource + ":"));
                    const all = keys.length > 0 && keys.every((key) => selectedSet.has(key));
                    const some = keys.some((key) => selectedSet.has(key));
                    return h("tr", { key: resource },
                        h("td", { style: Object.assign({}, tdStyle, { textAlign: "left", fontWeight: 600, whiteSpace: "nowrap" }) },
                            h("label", { className: "inline-flex items-center gap-2" },
                                h("input", { type: "checkbox", checked: all, ref: (node) => { if (node) node.indeterminate = some && !all; }, onChange: (event) => toggleMany(keys, event.target.checked) }),
                                labels[resource] || resource
                            )
                        ),
                        ...operations.map((op) => {
                            const key = resource + ":" + op;
                            const exists = options.some((option) => String(option.value) === key);
                            return h("td", { key: op, style: tdStyle },
                                exists ? h("input", { type: "checkbox", checked: selectedSet.has(key), onChange: (event) => toggle(key, event.target.checked), "aria-label": (labels[resource] || resource) + " " + op }) : h("span", { style: { color: "var(--color-ink-faint)" } }, "—")
                            );
                        })
                    );
                }))
            )
        );
    }

    register("field", "permission-matrix", PermissionMatrix);

    function RequestsCalendar({ data }) {
        const weekdays = ["Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"];
        const counts = new Map((data && data.days || []).map((day) => [day.date, day.count]));
        const cells = [];
        for (let i = 0; i < (data && data.first_weekday || 0); i++) {
            cells.push(h("div", { key: "blank-" + i, "aria-hidden": true, className: "min-h-20 rounded-md bg-surface-sunken/40" }));
        }
        for (let day = 1; day <= (data && data.days_in_month || 0); day++) {
            const date = data.month_key + "-" + String(day).padStart(2, "0");
            const count = counts.get(date) || 0;
            cells.push(h("div", {
                key: date,
                className: "min-h-20 rounded-md border border-line p-2",
                "aria-label": date + ": " + count + " requests"
            },
                h("div", { className: "text-xs text-ink-muted" }, String(day)),
                h("div", {
                    className: "mt-3 text-lg font-semibold tabular-nums",
                    style: { color: count ? "var(--color-accent)" : "var(--color-ink-faint)" }
                }, count ? count.toLocaleString() : "—"),
                h("div", { className: "text-xs text-ink-muted" }, count === 1 ? "request" : "requests")
            ));
        }

        return h("div", { className: "w-full" },
            h("div", { className: "mb-3 text-base font-semibold" }, data && data.month || "Requests"),
            h("div", { className: "grid grid-cols-7 gap-2" },
                ...weekdays.map((day) => h("div", {
                    key: day,
                    className: "pb-1 text-center text-xs font-medium text-ink-muted"
                }, day)),
                ...cells
            )
        );
    }

    register("widget", "requests-calendar", RequestsCalendar);
})();
