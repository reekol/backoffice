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
        const columnsButton = [...document.querySelectorAll("button")].find((button) => button.textContent.trim().startsWith("Columns"));
        const anchor = exportGroup || columnsButton?.parentElement;
        const toolbar = anchor?.parentElement;
        if (!toolbar) return;
        const previous = control === requestDayControl && liveUpdateControl?.parentElement === toolbar
            ? liveUpdateControl
            : anchor;
        if (control.parentElement !== toolbar || control.previousElementSibling !== previous) {
            previous.insertAdjacentElement("afterend", control);
        }
    }

    let requestCalendar = null;

    function localDateString(date) {
        const year = date.getFullYear();
        const month = String(date.getMonth() + 1).padStart(2, "0");
        const day = String(date.getDate()).padStart(2, "0");
        return year + "-" + month + "-" + day;
    }

    function positionRequestCalendar() {
        if (!requestCalendar || !requestDayControl) return;
        const rect = requestDayControl.getBoundingClientRect();
        const popup = requestCalendar;
        const width = Math.min(280, window.innerWidth - 16);
        popup.style.width = width + "px";
        const left = Math.max(8, Math.min(rect.right - width, window.innerWidth - width - 8));
        const estimatedHeight = popup.offsetHeight || 320;
        const below = rect.bottom + 8;
        const top = below + estimatedHeight <= window.innerHeight - 8
            ? below
            : Math.max(8, rect.top - estimatedHeight - 8);
        popup.style.left = left + "px";
        popup.style.top = top + "px";
    }

    function closeRequestCalendar() {
        if (requestCalendar) requestCalendar.remove();
        requestCalendar = null;
        if (requestDayControl) {
            const button = requestDayControl.querySelector("button");
            if (button) button.setAttribute("aria-expanded", "false");
        }
    }

    function openRequestCalendar() {
        closeRequestCalendar();
        const params = new URLSearchParams(window.location.search);
        const from = params.get("filter[timestamp][from]") || "";
        const to = params.get("filter[timestamp][to]") || "";
        const selected = from && from === to ? new Date(from + "T12:00:00") : new Date();
        const state = {
            year: selected.getFullYear(),
            month: selected.getMonth(),
            selected: from && from === to ? from : "",
        };

        const popup = document.createElement("div");
        popup.className = "admin-request-calendar";
        popup.setAttribute("role", "dialog");
        popup.setAttribute("aria-label", "Choose request day");
        popup.addEventListener("click", (event) => {
            const action = event.target.closest("[data-calendar-action]");
            if (!action) return;
            const command = action.dataset.calendarAction;
            if (command === "previous") {
                state.month--;
                if (state.month < 0) { state.month = 11; state.year--; }
                render();
            } else if (command === "next") {
                state.month++;
                if (state.month > 11) { state.month = 0; state.year++; }
                render();
            } else if (command === "today") {
                const today = new Date();
                state.year = today.getFullYear();
                state.month = today.getMonth();
                state.selected = localDateString(today);
                applyDate(state.selected);
            } else if (command === "clear") {
                const next = new URLSearchParams(window.location.search);
                next.delete("filter[timestamp][from]");
                next.delete("filter[timestamp][to]");
                next.delete("page");
                const query = next.toString();
                window.location.assign(window.location.pathname + (query ? "?" + query : ""));
            } else if (command === "date") {
                applyDate(action.dataset.date);
            }
        });

        function applyDate(value) {
            const next = new URLSearchParams(window.location.search);
            next.set("filter[timestamp][from]", value);
            next.set("filter[timestamp][to]", value);
            next.delete("tab");
            next.delete("page");
            const query = next.toString();
            window.location.assign(window.location.pathname + (query ? "?" + query : ""));
        }

        function render() {
            popup.replaceChildren();
            const header = document.createElement("div");
            header.className = "admin-request-calendar-header";
            const previous = document.createElement("button");
            previous.type = "button";
            previous.dataset.calendarAction = "previous";
            previous.setAttribute("aria-label", "Previous month");
            previous.textContent = "‹";
            const monthLabel = document.createElement("strong");
            monthLabel.textContent = new Date(state.year, state.month, 1).toLocaleDateString(undefined, { month: "long", year: "numeric" });
            const next = document.createElement("button");
            next.type = "button";
            next.dataset.calendarAction = "next";
            next.setAttribute("aria-label", "Next month");
            next.textContent = "›";
            header.append(previous, monthLabel, next);
            popup.appendChild(header);

            const grid = document.createElement("div");
            grid.className = "admin-request-calendar-grid";
            ["S", "M", "T", "W", "T", "F", "S"].forEach((day) => {
                const cell = document.createElement("span");
                cell.className = "admin-request-calendar-weekday";
                cell.textContent = day;
                grid.appendChild(cell);
            });
            const first = new Date(state.year, state.month, 1).getDay();
            const days = new Date(state.year, state.month + 1, 0).getDate();
            for (let i = 0; i < first; i++) {
                const empty = document.createElement("span");
                empty.className = "admin-request-calendar-empty";
                grid.appendChild(empty);
            }
            const todayValue = localDateString(new Date());
            for (let day = 1; day <= days; day++) {
                const value = localDateString(new Date(state.year, state.month, day));
                const cell = document.createElement("button");
                cell.type = "button";
                cell.className = "admin-request-calendar-day";
                cell.textContent = String(day);
                cell.dataset.calendarAction = "date";
                cell.dataset.date = value;
                if (value === state.selected) cell.classList.add("is-selected");
                if (value === todayValue) cell.classList.add("is-today");
                cell.setAttribute("aria-label", value);
                if (value === state.selected) cell.setAttribute("aria-pressed", "true");
                grid.appendChild(cell);
            }
            popup.appendChild(grid);

            const footer = document.createElement("div");
            footer.className = "admin-request-calendar-footer";
            const todayButton = document.createElement("button");
            todayButton.type = "button";
            todayButton.dataset.calendarAction = "today";
            todayButton.textContent = "Today";
            const clearButton = document.createElement("button");
            clearButton.type = "button";
            clearButton.dataset.calendarAction = "clear";
            clearButton.textContent = "Clear";
            footer.append(todayButton, clearButton);
            popup.appendChild(footer);
            positionRequestCalendar();
        }

        requestCalendar = popup;
        document.body.appendChild(popup);
        render();
        positionRequestCalendar();
        const button = requestDayControl && requestDayControl.querySelector("button");
        if (button) button.setAttribute("aria-expanded", "true");
    }

    function syncRequestDayControl() {
        if (!isRequestsListPage()) {
            closeRequestCalendar();
            if (requestDayControl) requestDayControl.remove();
            requestDayControl = null;
            return;
        }
        if (!requestDayControl) {
            const wrapper = document.createElement("div");
            wrapper.className = "admin-request-day-picker";
            const button = document.createElement("button");
            button.type = "button";
            button.className = "admin-request-day-button";
            button.setAttribute("aria-label", "Select a day");
            button.setAttribute("aria-haspopup", "dialog");
            button.setAttribute("aria-expanded", "false");
            button.innerHTML = '<svg viewBox="0 0 24 24" aria-hidden="true" focusable="false"><rect x="3" y="5" width="18" height="16" rx="2"></rect><path d="M16 3v4M8 3v4M3 10h18"></path></svg><span>Choose day</span>';
            button.addEventListener("click", () => requestCalendar ? closeRequestCalendar() : openRequestCalendar());
            wrapper.appendChild(button);
            requestDayControl = wrapper;
        }
        const params = new URLSearchParams(window.location.search);
        const from = params.get("filter[timestamp][from]") || "";
        const to = params.get("filter[timestamp][to]") || "";
        const label = requestDayControl.querySelector("span");
        const button = requestDayControl.querySelector("button");
        label.textContent = from && from === to ? from : "Choose day";
        button.title = from && from === to ? "Filter requests for " + from : "Choose a day";
        placeToolbarControl(requestDayControl);
    }

    document.addEventListener("click", (event) => {
        if (requestCalendar && !requestCalendar.contains(event.target) && !requestDayControl?.contains(event.target)) {
            closeRequestCalendar();
        }
    });
    document.addEventListener("keydown", (event) => {
        if (event.key === "Escape" && requestCalendar) {
            closeRequestCalendar();
        }
    });
    window.addEventListener("resize", positionRequestCalendar);
    window.addEventListener("scroll", positionRequestCalendar, true);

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

    const liveUpdateObserver = new MutationObserver((mutations) => {
        // Calendar rendering is local UI work; do not feed its own DOM changes
        // back into the admin toolbar synchronizer.
        const affectsAdmin = mutations.some((mutation) => {
            if (mutation.target instanceof Element && mutation.target.closest(".admin-request-calendar")) return false;
            const changedNodes = [...mutation.addedNodes, ...mutation.removedNodes];
            return !changedNodes.length || changedNodes.some((node) => {
                if (!(node instanceof Element)) return true;
                return !node.matches(".admin-request-calendar") && !node.closest(".admin-request-calendar");
            });
        });
        if (affectsAdmin) syncLiveUpdateControl();
    });
    liveUpdateObserver.observe(document.documentElement, { childList: true, subtree: true });
    window.addEventListener("popstate", syncLiveUpdateControl);
    syncLiveUpdateControl();

})();
