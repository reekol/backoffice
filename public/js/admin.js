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

    // Per-resource, opt-in live updates.
    const liveUpdateResources = new Set(["users", "groups", "requests", "stats", "integrations", "endpoints"]);
    let liveUpdateSource = null;
    let liveUpdateControl = null;
    let liveUpdateReloadTimer = null;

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

    function syncLiveUpdateControl() {
        const resource = currentResource();
        if (!resource) {
            stopLiveUpdates();
            if (liveUpdateControl) liveUpdateControl.remove();
            liveUpdateControl = null;
            return;
        }
        if (liveUpdateControl && liveUpdateControl.dataset.resource === resource) return;

        stopLiveUpdates();
        if (liveUpdateControl) liveUpdateControl.remove();

        const key = "admin.live-updates." + resource;
        let enabled = false;
        try { enabled = localStorage.getItem(key) === "true"; } catch (_) {}

        if (!document.getElementById("admin-live-update-switch-style")) {
            const style = document.createElement("style");
            style.id = "admin-live-update-switch-style";
            style.textContent = `
                .admin-live-update-switch {
                    position: fixed;
                    left: 266px;
                    bottom: 18px;
                    z-index: 10000 !important;
                    display: inline-flex !important;
                    visibility: visible !important;
                    opacity: 1 !important;
                    align-items: center;
                    gap: 10px;
                    padding: 10px 13px;
                    border: 1px solid var(--color-line, #343a46);
                    border-radius: 999px;
                    background: var(--color-surface, #171b24);
                    color: var(--color-ink, #e5e7eb);
                    box-shadow: 0 5px 18px #00000030;
                    font: 500 13px/1 system-ui, sans-serif;
                    cursor: pointer;
                    transition: border-color .18s ease, box-shadow .18s ease;
                }
                .admin-live-update-switch:hover {
                    border-color: var(--color-accent, #7185ff);
                    box-shadow: 0 6px 22px #00000040;
                }
                .admin-live-update-switch:focus-visible {
                    outline: 2px solid var(--color-accent, #7185ff);
                    outline-offset: 3px;
                }
                .admin-live-update-track {
                    position: relative;
                    width: 34px;
                    height: 20px;
                    flex: 0 0 34px;
                    border-radius: 999px;
                    background: var(--color-line-strong, #596170);
                    transition: background .18s ease;
                }
                .admin-live-update-thumb {
                    position: absolute;
                    top: 3px;
                    left: 3px;
                    width: 14px;
                    height: 14px;
                    border-radius: 50%;
                    background: white;
                    box-shadow: 0 1px 3px #00000040;
                    transition: transform .18s ease;
                }
                .admin-live-update-switch[aria-checked="true"] .admin-live-update-track {
                    background: var(--color-accent, #6478f5);
                }
                .admin-live-update-switch[aria-checked="true"] .admin-live-update-thumb {
                    transform: translateX(14px);
                }
                @media (prefers-reduced-motion: reduce) {
                    .admin-live-update-switch, .admin-live-update-track, .admin-live-update-thumb {
                        transition: none;
                    }
                }
            `;
            document.head.appendChild(style);
        }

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
        document.body.appendChild(wrapper);
        liveUpdateControl = wrapper;
        if (enabled) startLiveUpdates(resource);
    }

    const liveUpdateObserver = new MutationObserver(syncLiveUpdateControl);
    liveUpdateObserver.observe(document.documentElement, { childList: true, subtree: true });
    window.addEventListener("popstate", syncLiveUpdateControl);
    syncLiveUpdateControl();

})();
