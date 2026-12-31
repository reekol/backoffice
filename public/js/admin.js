// Custom fields for the Tungsten admin panel.
(() => {
    // Load admin custom styles from a same-origin stylesheet (CSP blocks inline styles).
    if (!document.querySelector('link[data-admin-custom-styles]')) {
        const stylesheet = document.createElement("link");
        stylesheet.rel = "stylesheet";
        stylesheet.href = "/css/admin.css";
        stylesheet.dataset.adminCustomStyles = "true";
        document.head.appendChild(stylesheet);
    }

    const { h, register } = window.Admin;

    // Desktop sidebar collapse: keep the panel's own navigation and routing intact.
    const sidebarPreferenceKey = "admin.sidebar.collapsed";
    function syncSidebarCollapse() {
        const sidebar = document.querySelector(".adm-sidebar");
        if (!sidebar) return;

        let toggle = sidebar.querySelector(".admin-sidebar-toggle");
        if (!toggle) {
            toggle = document.createElement("button");
            toggle.type = "button";
            toggle.className = "admin-sidebar-toggle";
            toggle.innerHTML = '<svg viewBox="0 0 24 24" aria-hidden="true" focusable="false"><path d="M4 6h16M4 12h16M4 18h16"></path></svg>';
            toggle.addEventListener("click", () => {
                const collapsed = !sidebar.classList.contains("admin-sidebar-collapsed");
                sidebar.classList.toggle("admin-sidebar-collapsed", collapsed);
                toggle.setAttribute("aria-expanded", String(!collapsed));
                toggle.setAttribute("aria-label", collapsed ? "Expand sidebar" : "Collapse sidebar");
                toggle.title = collapsed ? "Expand sidebar" : "Collapse sidebar";
                try { localStorage.setItem(sidebarPreferenceKey, String(collapsed)); } catch (_) {}
            });
            const brandLink = sidebar.querySelector(":scope > div:first-child > a");
            if (brandLink) brandLink.insertAdjacentElement("afterend", toggle);
        }

        if (!sidebar.dataset.sidebarPreferenceApplied) {
            let collapsed = false;
            try { collapsed = localStorage.getItem(sidebarPreferenceKey) === "true"; } catch (_) {}
            sidebar.classList.toggle("admin-sidebar-collapsed", collapsed);
            sidebar.dataset.sidebarPreferenceApplied = "true";
        }

        const collapsed = sidebar.classList.contains("admin-sidebar-collapsed");
        toggle.setAttribute("aria-expanded", String(!collapsed));
        toggle.setAttribute("aria-label", collapsed ? "Expand sidebar" : "Collapse sidebar");
        toggle.title = collapsed ? "Expand sidebar" : "Collapse sidebar";

        // Temporarily expand the sidebar while the profile menu is open.
        // Restore it only when the profile button itself closes the menu;
        // outside clicks, Escape, and menu actions leave it expanded.
        const profileButton = sidebar.querySelector(":scope > div:last-child button[aria-haspopup=\"menu\"]");
        if (profileButton && !profileButton.dataset.sidebarMenuBehavior) {
            profileButton.dataset.sidebarMenuBehavior = "true";
            profileButton.addEventListener("click", () => {
                const menuOpen = profileButton.getAttribute("aria-expanded") === "true";
                if (menuOpen) {
                    profileButton.dataset.restoreRequestedByProfileClick = "true";
                } else {
                    profileButton.dataset.restoreCollapsed = String(sidebar.classList.contains("admin-sidebar-collapsed"));
                    delete profileButton.dataset.restoreRequestedByProfileClick;
                }
            }, true);

            const profileMenuStateObserver = new MutationObserver(() => {
                const menuOpen = profileButton.getAttribute("aria-expanded") === "true";
                if (menuOpen && profileButton.dataset.restoreCollapsed === "true") {
                    sidebar.classList.remove("admin-sidebar-collapsed");
                    toggle.setAttribute("aria-expanded", "true");
                    toggle.setAttribute("aria-label", "Collapse sidebar");
                    toggle.title = "Collapse sidebar";
                } else if (!menuOpen) {
                    if (profileButton.dataset.restoreRequestedByProfileClick === "true" &&
                        profileButton.dataset.restoreCollapsed === "true") {
                        sidebar.classList.add("admin-sidebar-collapsed");
                        toggle.setAttribute("aria-expanded", "false");
                        toggle.setAttribute("aria-label", "Expand sidebar");
                        toggle.title = "Expand sidebar";
                    }
                    delete profileButton.dataset.restoreCollapsed;
                    delete profileButton.dataset.restoreRequestedByProfileClick;
                }
            });
            profileMenuStateObserver.observe(profileButton, { attributes: true, attributeFilter: ["aria-expanded"] });
        }

        sidebar.querySelectorAll(".adm-menu a").forEach((link) => {
            const label = link.textContent.trim().replace(/\\s+/g, " ");
            if (label) {
                link.setAttribute("aria-label", label);
                link.title = label;
            }
        });
        const search = sidebar.querySelector(":scope > div.px-3.pt-3 > button");
        if (search && !search.classList.contains("admin-sidebar-toggle")) {
            search.setAttribute("aria-label", "Search");
            search.title = "Search";
        }
    }

    const sidebarObserver = new MutationObserver(syncSidebarCollapse);
    sidebarObserver.observe(document.documentElement, { childList: true, subtree: true });
    syncSidebarCollapse();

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
    function SecretSettingField({ id, value, onChange, onBlur, invalid, describedBy }) {
        const React = window.Admin.React;
        const [revealed, setRevealed] = React.useState(false);
        return h("div", { className: "admin-secret-setting-field" },
            h("input", {
                id,
                name: "value",
                type: revealed ? "text" : "password",
                value: value == null ? "" : String(value),
                autoComplete: "new-password",
                spellCheck: false,
                onChange: (event) => onChange(event.target.value),
                onBlur,
                "aria-invalid": !!invalid || undefined,
                "aria-describedby": describedBy,
                className: "adm-input h-11 w-full rounded-md border border-line-strong bg-surface px-4 pe-16 text-sm focus:border-accent focus:outline-none focus:ring-2 focus:ring-accent/70"
            }),
            h("button", {
                type: "button",
                className: "admin-secret-setting-reveal",
                onClick: () => setRevealed((current) => !current),
                "aria-label": revealed ? "Hide value" : "Show value",
                title: revealed ? "Hide value" : "Show value"
            }, revealed ? "Hide" : "Show")
        );
    }


    register("field", "setting-secret", SecretSettingField);

    // Copy a setting's value directly from its table cell.
    function CopySettingValue({ value, full }) {
        const text = value == null ? "" : String(value);

        if (full) return h("span", { className: "whitespace-pre-wrap break-all" }, text);

        return h("div", { className: "flex min-w-0 items-center gap-2" },
            h("span", { className: "min-w-0 flex-1 truncate", title: text }, text),
            h("button", {
                type: "button",
                className: "inline-flex h-7 w-7 shrink-0 items-center justify-center rounded text-ink-muted hover:bg-surface-sunken hover:text-ink focus:outline-none focus:ring-2 focus:ring-accent",
                "aria-label": "Copy setting value",
                title: "Copy to clipboard",
                onClick: (event) => {
                    event.stopPropagation();
                    if (!navigator.clipboard || !navigator.clipboard.writeText) {
                        window.Admin.notify("Clipboard access is unavailable.");
                        return;
                    }
                    navigator.clipboard.writeText(text)
                        .then(() => window.Admin.notify("Value copied to clipboard."))
                        .catch(() => window.Admin.notify("Could not copy value to clipboard."));
                }
            },
                h("svg", {
                    viewBox: "0 0 24 24",
                    width: "16",
                    height: "16",
                    fill: "none",
                    stroke: "currentColor",
                    strokeWidth: "1.8",
                    strokeLinecap: "round",
                    strokeLinejoin: "round",
                    "aria-hidden": "true"
                },
                    h("rect", { x: "8", y: "8", width: "12", height: "12", rx: "2" }),
                    h("path", { d: "M16 8V5a1 1 0 0 0-1-1H5a1 1 0 0 0-1 1v10a1 1 0 0 0 1 1h3" })
                )
            )
        );
    }

    register("column", "copy-setting-value", CopySettingValue);

    // The column renderer receives the cell value, not the whole record.
    // Read the adjacent Secret boolean from the rendered row/detail record.


    function PermissionMatrix({ id, field, value, onChange, invalid, describedBy }) {
        const options = Array.isArray(field && field.options) ? field.options : [];
        let selected = [];
        if (Array.isArray(value)) selected = value;
        else if (typeof value === "string" && value.trim()) {
            try { selected = JSON.parse(value); } catch (_) { selected = []; }
        }
        const selectedSet = new Set(selected);
        const operations = ["access", "view", "create", "update", "delete", "restore", "force_delete", "export", "import", "action", "fetch_rates"];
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
    // Render Stats for the invoice's integration and billing month.
    // Display timestamps consistently as YYYY-MM-DD HH:mm:ss.
    function FullDateTime({ value }) {
        if (value == null || value === "") return h("span", null, "—");
        const date = new Date(value);
        if (Number.isNaN(date.getTime())) return h("span", null, String(value));
        const pad = (part) => String(part).padStart(2, "0");
        const formatted = date.getUTCFullYear() + "-" +
            pad(date.getUTCMonth() + 1) + "-" +
            pad(date.getUTCDate()) + " " +
            pad(date.getUTCHours()) + ":" +
            pad(date.getUTCMinutes()) + ":" +
            pad(date.getUTCSeconds());
        return h("time", { dateTime: date.toISOString() }, formatted);
    }

    register("column", "full-datetime", FullDateTime);

    function InvoiceIntegrationHold({ value }) {
        const React = window.Admin.React;
        const [state, setState] = React.useState({ loading: true, hold: null, error: false });
        const integrationID = value == null ? "" : String(value);

        React.useEffect(() => {
            let active = true;
            if (!integrationID) {
                setState({ loading: false, hold: null, error: true });
                return () => { active = false; };
            }
            window.Admin.request("GET", window.Admin.path + "/api/r/integrations/" + encodeURIComponent(integrationID))
                .then((response) => {
                    const integration = response && response.data;
                    if (!integration || integration.hold == null) throw new Error("Integration hold is missing.");
                    if (active) setState({ loading: false, hold: Number(integration.hold), error: false });
                })
                .catch(() => {
                    if (active) setState({ loading: false, hold: null, error: true });
                });
            return () => { active = false; };
        }, [integrationID]);

        if (state.loading) return h("span", { className: "text-ink-muted" }, "—");
        if (state.error || !Number.isFinite(state.hold)) return h("span", { className: "text-ink-muted" }, "—");
        return h("span", { className: "tabular-nums" }, String(state.hold) + "%");
    }

    register("column", "invoice-integration-hold", InvoiceIntegrationHold);

    function InvoiceMonthlyStats({ value }) {
        const React = window.Admin.React;
        const [state, setState] = React.useState({ loading: true, rows: [], error: "" });
        const invoiceID = value == null ? "" : String(value);

        React.useEffect(() => {
            let active = true;
            if (!invoiceID) {
                setState({ loading: false, rows: [], error: "Invoice ID is missing." });
                return () => { active = false; };
            }
            setState({ loading: true, rows: [], error: "" });
            window.Admin.request("GET", window.Admin.path + "/api/view/invoices/" + encodeURIComponent(invoiceID))
                .then((response) => {
                    const invoice = response && response.data;
                    if (!invoice || invoice.integration_id == null || !invoice.month) {
                        throw new Error("Invoice integration or billing month is missing.");
                    }
                    const query = new URLSearchParams();
                    query.set("filter[integration_id]", String(invoice.integration_id));
                    query.set("search", String(invoice.month));
                    query.set("per_page", "100");
                    return window.Admin.request("GET", window.Admin.path + "/api/r/stats?" + query.toString())
                        .then((statsResponse) => ({ invoice, statsResponse }));
                })
                .then(({ invoice, statsResponse }) => {
                    if (!active) return;
                    const stats = statsResponse && Array.isArray(statsResponse.data) ? statsResponse.data : [];
                    const monthMarker = "." + invoice.month + ".eur.";
                    const rows = stats
                        .filter((stat) => typeof stat.name === "string" &&
                            stat.name.startsWith("stats.") && stat.name.includes(monthMarker))
                        .map((stat) => {
                            const markerIndex = stat.name.indexOf(monthMarker);
                            return {
                                name: stat.name.slice(markerIndex + monthMarker.length),
                                value: Number(stat.value),
                            };
                        })
                        .filter((stat) => stat.name !== "")
                        .sort((a, b) => {
                            const order = ["deposits", "withdrawals", "ggr", "hold"];
                            const ai = order.indexOf(a.name), bi = order.indexOf(b.name);
                            return (ai < 0 ? order.length : ai) - (bi < 0 ? order.length : bi) || a.name.localeCompare(b.name);
                        });
                    setState({ loading: false, rows, error: "" });
                })
                .catch((error) => {
                    if (active) setState({ loading: false, rows: [], error: error instanceof Error ? error.message : "Could not load monthly statistics." });
                });
            return () => { active = false; };
        }, [invoiceID]);

        if (state.loading) return h("p", { className: "text-sm text-ink-muted" }, "Loading monthly statistics…");
        if (state.error) return h("p", { className: "text-sm text-danger" }, state.error);
        if (!state.rows.length) return h("p", { className: "text-sm text-ink-muted" }, "No statistics found for this integration and month.");

        const money = new Intl.NumberFormat(undefined, { style: "currency", currency: "EUR", minimumFractionDigits: 2, maximumFractionDigits: 2 });
        const label = (name) => name.split(/[._-]+/).map((part) => part.toUpperCase() === "GGR" ? "GGR" : part.charAt(0).toUpperCase() + part.slice(1)).join(" ");
        return h("div", { className: "w-full overflow-x-auto rounded-lg border border-line" },
            h("table", { className: "adm-table w-full text-sm" },
                h("thead", null, h("tr", { className: "border-b border-line bg-surface-sunken/60 text-start text-xs text-ink-muted" },
                    h("th", { className: "px-3 py-2 text-start font-medium" }, "Metric"),
                    h("th", { className: "px-3 py-2 text-end font-medium" }, "EUR"))),
                h("tbody", null, state.rows.map((row) =>
                    h("tr", { key: row.name, className: "border-b border-line last:border-0" },
                        h("td", { className: "px-3 py-2" }, label(row.name)),
                        h("td", { className: "px-3 py-2 text-end tabular-nums" }, Number.isFinite(row.value) ? money.format(row.value) : "—"))))));
    }

    register("column", "invoice-monthly-stats", InvoiceMonthlyStats);


    // Per-resource, opt-in live updates.
    const liveUpdateResources = new Set(["users", "groups", "requests", "stats", "integrations", "endpoints", "currencies", "settings"]);
    let liveUpdateSource = null;
    let liveUpdateControl = null;
    let liveUpdateReloadTimer = null;
    let requestDayControl = null;

    function currentResource() {
        const segments = window.location.pathname.split("/").filter(Boolean).map((part) => {
            try { return decodeURIComponent(part); } catch (_) { return part; }
        });
        const resourceIndex = segments.findIndex((part) => part === "r" || part === "resources");
        if (resourceIndex >= 0 && liveUpdateResources.has(segments[resourceIndex + 1])) {
            return segments[resourceIndex + 1];
        }
        // Support resource routes that expose the resource directly under /admin.
        return segments.find((part) => liveUpdateResources.has(part)) || null;
    }

    function isRequestsListPage() {
        const path = window.location.pathname.replace(/\/$/, "");
        return path.endsWith("/r/requests") || path.endsWith("/resources/requests") || path.endsWith("/requests");
    }

    function placeToolbarControl(control) {
        const exportGroup = document.querySelector('[role="group"][aria-label="Export"]');
        const columnsButton = [...document.querySelectorAll("button")].find((button) =>
            button.textContent.trim().startsWith("Columns")
        );
        const anchor = exportGroup || columnsButton?.parentElement;
        const toolbar = anchor?.parentElement;
        if (!toolbar) return;

        // Keep the day picker first, followed by live updates. Neither control
        // depends on the built-in tabs, which may be absent during SPA transitions.
        const insertionPoint = control === liveUpdateControl &&
            requestDayControl?.parentElement === toolbar
            ? requestDayControl
            : anchor;
        if (control.parentElement !== toolbar || control.previousElementSibling !== insertionPoint) {
            insertionPoint.insertAdjacentElement("afterend", control);
        }
    }

    function syncRequestDayControl() {
        if (!isRequestsListPage()) {
            if (requestDayControl) requestDayControl.remove();
            requestDayControl = null;
            return;
        }
        if (!requestDayControl) {
            const wrapper = document.createElement("div");
            wrapper.className = "admin-request-day-picker";
            const input = document.createElement("input");
            input.type = "date";
            input.className = "admin-request-day-input";
            input.setAttribute("aria-label", "Select request day");
            const params = new URLSearchParams(window.location.search);
            const from = params.get("filter[timestamp][from]") || "";
            const to = params.get("filter[timestamp][to]") || "";
            input.value = from === to ? from : "";

            const button = document.createElement("button");
            button.type = "button";
            button.className = "admin-request-day-button";
            button.setAttribute("aria-label", "Select a day");
            button.innerHTML = '<svg viewBox="0 0 24 24" aria-hidden="true" focusable="false"><rect x="3" y="5" width="18" height="16" rx="2"></rect><path d="M16 3v4M8 3v4M3 10h18"></path></svg><span></span>';
            const label = button.querySelector("span");
            const updateLabel = () => {
                label.textContent = input.value || "Choose day";
                button.title = input.value ? "Filter requests for " + input.value : "Choose a day";
            };
            updateLabel();

            button.addEventListener("click", () => {
                if (typeof input.showPicker === "function") input.showPicker();
                else input.click();
            });
            input.addEventListener("change", () => {
                if (!input.value) return;
                const next = new URLSearchParams(window.location.search);
                next.set("filter[timestamp][from]", input.value);
                next.set("filter[timestamp][to]", input.value);
                next.delete("tab");
                next.delete("page");
                const query = next.toString();
                const nextURL = window.location.pathname + (query ? "?" + query : "");
                // Notify Tungsten's history router so the list updates without a document reload.
                window.history.pushState(null, "", nextURL);
                window.dispatchEvent(new PopStateEvent("popstate", { state: null }));
            });

            wrapper.append(input, button);
            requestDayControl = wrapper;
        }
        placeToolbarControl(requestDayControl);
    }


    // Show the process-local Laravel ticks beneath the Settings resource table.
    let tickPanel = null;
    let tickPanelRefreshTimer = null;
    let tickPanelCountdownTimer = null;
    let tickPanelServerOffset = 0;
    let tickPanelRows = [];

    function isSettingsListPage() {
        const path = window.location.pathname.replace(/\/$/, "");
        return path.endsWith("/r/settings") || path.endsWith("/resources/settings") || path.endsWith("/settings");
    }

    function tickPanelAnchor() {
        const table = document.querySelector("table.adm-table");
        if (!table) return null;

        const tableViewport = table.closest(".overflow-x-auto") || table;
        // The viewport only wraps the table itself. Keep the ticks panel outside
        // the complete resource card, including its pagination footer.
        for (let parent = tableViewport.parentElement; parent; parent = parent.parentElement) {
            const hasPagination = parent.querySelector("select") &&
                parent.querySelectorAll("button").length >= 2;
            if (hasPagination) return parent;
            if (parent.tagName === "MAIN") break;
        }

        return tableViewport.parentElement || tableViewport;
    }

    function tickCell(value, className) {
        const cell = document.createElement("td");
        cell.className = className || "admin-ticks-cell";
        cell.textContent = value == null || value === "" ? "—" : String(value);
        return cell;
    }

    function tickCountdown(nextRunAt) {
        const remaining = new Date(nextRunAt).getTime() - (Date.now() + tickPanelServerOffset);
        if (!Number.isFinite(remaining)) return "—";
        if (remaining <= 0) return "Due";
        const seconds = Math.ceil(remaining / 1000);
        const days = Math.floor(seconds / 86400);
        const hours = Math.floor((seconds % 86400) / 3600);
        const minutes = Math.floor((seconds % 3600) / 60);
        const rest = seconds % 60;
        if (days) return days + "d " + hours + "h " + minutes + "m";
        if (hours) return hours + "h " + minutes + "m " + rest + "s";
        if (minutes) return minutes + "m " + rest + "s";
        return rest + "s";
    }

    function renderTickRows() {
        if (!tickPanel) return;
        const body = tickPanel.querySelector("tbody");
        body.replaceChildren();
        if (!tickPanelRows.length) {
            const row = document.createElement("tr");
            const cell = tickCell("No ticks are registered in this process.");
            cell.colSpan = 8;
            row.appendChild(cell);
            body.appendChild(row);
            return;
        }
        for (const tick of tickPanelRows) {
            const row = document.createElement("tr");
            row.append(
                tickCell(tick.name),
                tickCell(tick.every),
                tickCell(tick.jitter),
                tickCell(tick.immediately ? "Yes" : "No"),
                tickCell(tick.run_on_shutdown ? "Yes" : "No"),
                tickCell(tick.last_execution_at ? new Date(tick.last_execution_at).toISOString().slice(0, 19).replace("T", " ") + " UTC": "Not run yet"),
                tickCell(tick.execution_running ? "Running" : (tick.next_execution_at ? tickCountdown(tick.next_execution_at) : "Not scheduled"), "admin-ticks-cell admin-ticks-countdown"),
                tickCell(tick.configuration, "admin-ticks-cell admin-ticks-configuration")
            );
            row.dataset.nextExecutionAt = tick.next_execution_at || "";
            row.dataset.executionRunning = String(!!tick.execution_running);
            body.appendChild(row);
        }
    }

    function updateTickCountdowns() {
        if (!tickPanel) return;
        tickPanel.querySelectorAll("tbody tr[data-next-execution-at]").forEach((row) => {
            const cell = row.querySelector(".admin-ticks-countdown");
            if (cell) cell.textContent = row.dataset.executionRunning === "true" ? "Running" : (row.dataset.nextExecutionAt ? tickCountdown(row.dataset.nextExecutionAt) : "Not scheduled");
        });
    }

    async function refreshTickPanel() {
        if (!tickPanel) return;
        try {
            const response = await window.Admin.request("GET", "/admin-live/ticks");
            const data = response && response.data;
            if (!data || !Array.isArray(data.ticks)) throw new Error("Unexpected tick status response");
            tickPanelRows = data.ticks;
            const serverTime = new Date(data.server_time).getTime();
            tickPanelServerOffset = Number.isFinite(serverTime) ? serverTime - Date.now() : 0;
            renderTickRows();
        } catch (error) {
            const body = tickPanel.querySelector("tbody");
            body.replaceChildren();
            const row = document.createElement("tr");
            const cell = tickCell(error instanceof Error ? error.message : "Could not load tick status.");
            cell.colSpan = 8;
            row.appendChild(cell);
            body.appendChild(row);
        }
    }

    function stopTickPanel() {
        if (tickPanelRefreshTimer) clearInterval(tickPanelRefreshTimer);
        if (tickPanelCountdownTimer) clearInterval(tickPanelCountdownTimer);
        tickPanelRefreshTimer = null;
        tickPanelCountdownTimer = null;
        if (tickPanel) tickPanel.remove();
        tickPanel = null;
        tickPanelRows = [];
    }

    function syncTickPanel() {
        if (!isSettingsListPage()) {
            if (tickPanel) stopTickPanel();
            return;
        }
        const anchor = tickPanelAnchor();
        if (!anchor) return;
        if (!tickPanel) {
            const section = document.createElement("section");
            section.className = "admin-running-ticks";
            section.innerHTML = '<div class="admin-running-ticks-heading"><div><h2>Running ticks</h2><p>Registered ticks and the expected start of their next actual execution. Countdown is synchronized with the server.</p></div><span class="admin-running-ticks-live">Live</span></div><div class="admin-running-ticks-scroll"><table><thead><tr><th>Tick</th><th>Every</th><th>Jitter</th><th>Immediate</th><th>On shutdown</th><th>Last execution start (UTC)</th><th>Next execution starts in</th><th>Configuration</th></tr></thead><tbody><tr><td colspan="8">Loading tick status…</td></tr></tbody></table></div>';
            tickPanel = section;
            anchor.insertAdjacentElement("afterend", section);
            refreshTickPanel();
            tickPanelRefreshTimer = setInterval(refreshTickPanel, 10000);
            tickPanelCountdownTimer = setInterval(updateTickCountdowns, 1000);
        } else if (tickPanel.previousElementSibling !== anchor) {
            anchor.insertAdjacentElement("afterend", tickPanel);
        }
    }

    function stopLiveUpdates() {
        if (liveUpdateSource) {
            liveUpdateSource.close();
            liveUpdateSource = null;
        }
        if (liveUpdateReloadTimer) {
            clearTimeout(liveUpdateReloadTimer);
            liveUpdateReloadTimer = null;
        }
    }

    function startLiveUpdates(resource) {
        if (liveUpdateSource) liveUpdateSource.close();
        liveUpdateSource = new EventSource("/admin-live/events");
        liveUpdateSource.addEventListener("model-changed", (event) => {
            let change;
            try { change = JSON.parse(event.data); } catch (_) { return; }
            if (!change || change.resource !== resource) return;
            if (liveUpdateReloadTimer) clearTimeout(liveUpdateReloadTimer);
            liveUpdateReloadTimer = setTimeout(() => {
                const path = window.location.pathname.replace(/\/$/, "");
                const resourcePath = "/admin/r/" + resource;
                const isResourceView = path === resourcePath || path.startsWith(resourcePath + "/");
                const isForm = /\/(create|edit)(\/|$)/.test(path);
                if (isResourceView && !isForm) window.location.reload();
            }, 1000);
        });
    }

    function placeLiveUpdateControl() {
        if (!liveUpdateControl) return;
        placeToolbarControl(liveUpdateControl);
    }

    function syncLiveUpdateControl() {
        syncTickPanel();
        const resource = currentResource();
        if (!resource) {
            stopLiveUpdates();
            if (liveUpdateControl) liveUpdateControl.remove();
            liveUpdateControl = null;
            syncRequestDayControl();
            return;
        }
        if (liveUpdateControl && liveUpdateControl.dataset.resource === resource) {
            placeLiveUpdateControl();
            syncRequestDayControl();
            return;
        }

        stopLiveUpdates();
        if (liveUpdateControl) liveUpdateControl.remove();

        const key = "admin.live-updates." + resource;
        let enabled = false;
        try { enabled = localStorage.getItem(key) === "true"; } catch (_) {}

        const wrapper = document.createElement("button");
        wrapper.type = "button";
        wrapper.className = "admin-live-update-switch";
        wrapper.dataset.resource = resource;
        wrapper.setAttribute("role", "switch");
        wrapper.setAttribute("aria-label", "Live updates");
        wrapper.setAttribute("aria-checked", String(enabled));
        const track = document.createElement("span");
        track.className = "admin-live-update-track";
        track.setAttribute("aria-hidden", "true");
        const thumb = document.createElement("span");
        thumb.className = "admin-live-update-thumb";
        track.appendChild(thumb);
        const label = document.createElement("span");
        label.textContent = "Live updates";
        wrapper.append(track, label);
        wrapper.addEventListener("click", () => {
            enabled = !enabled;
            wrapper.setAttribute("aria-checked", String(enabled));
            try { localStorage.setItem(key, String(enabled)); } catch (_) {}
            if (enabled) startLiveUpdates(resource);
            else stopLiveUpdates();
        });
        liveUpdateControl = wrapper;
        placeLiveUpdateControl();
        syncRequestDayControl();
        if (enabled) startLiveUpdates(resource);
    }

    const liveUpdateObserver = new MutationObserver(syncLiveUpdateControl);
    liveUpdateObserver.observe(document.documentElement, { childList: true, subtree: true });
    window.addEventListener("popstate", syncLiveUpdateControl);
    syncLiveUpdateControl();

})();
