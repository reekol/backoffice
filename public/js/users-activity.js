(() => {
    const pagePattern = /^(.*)\/(?:r|resources)\/users\/?$/;
    let activeRoot = null;
    let observer;

    function escapeText(value) {
        return value == null ? "" : String(value);
    }

    function actionLabel(action) {
        const labels = {
            created: "created",
            updated: "updated",
            deleted: "deleted",
            restored: "restored",
            force_deleted: "permanently deleted",
            imported: "imported",
            settings: "updated settings",
            profile: "updated profile",
            two_factor_on: "enabled two-factor authentication",
            two_factor_off: "disabled two-factor authentication",
            recovery_codes: "regenerated recovery codes",
            roles: "updated roles"
        };
        return labels[action] || String(action || "performed an action").replace(/_/g, " ");
    }

    function dateLabel(value) {
        const date = new Date(value);
        if (Number.isNaN(date.getTime())) return escapeText(value);
        return new Intl.DateTimeFormat(undefined, {
            dateStyle: "medium",
            timeStyle: "short"
        }).format(date);
    }

    function element(tag, className, value) {
        const node = document.createElement(tag);
        if (className) node.className = className;
        if (value !== undefined) node.textContent = escapeText(value);
        return node;
    }

    function renderChanges(entry) {
        if (!entry.changes || typeof entry.changes !== "object") return null;
        const pairs = Object.entries(entry.changes);
        if (!pairs.length) return null;
        const list = element("ul", "users-activity-changes");
        pairs.forEach(([name, change]) => {
            const item = element("li");
            item.appendChild(element("span", "users-activity-change-name", name.replace(/_/g, " ")));
            if (entry.action === "updated" && change && typeof change === "object" &&
                Object.prototype.hasOwnProperty.call(change, "from")) {
                item.appendChild(element("span", "users-activity-old", change.from == null ? "—" : change.from));
                item.appendChild(element("span", "users-activity-arrow", "→"));
                item.appendChild(element("span", "users-activity-new", change.to == null ? "—" : change.to));
            } else if (typeof change !== "object" || change === null) {
                item.appendChild(element("span", "users-activity-new", change));
            } else {
                item.appendChild(element("span", "users-activity-new", JSON.stringify(change)));
            }
            list.appendChild(item);
        });
        return list;
    }

    function renderEntry(entry) {
        const item = element("li", "users-activity-entry");
        const actor = element("span", "users-activity-actor", entry.user_name || "Unknown user");
        const sentence = element("p", "users-activity-summary");
        sentence.append(actor, document.createTextNode(" " + actionLabel(entry.action) + " "));
        const target = entry.title || (entry.record_id ? "#" + entry.record_id : entry.resource);
        sentence.appendChild(element("strong", "users-activity-target", target));
        if (entry.resource && entry.record_id) {
            sentence.appendChild(element("span", "users-activity-resource", " · " + entry.resource));
        }
        item.appendChild(sentence);
        const changes = renderChanges(entry);
        if (changes) item.appendChild(changes);
        item.appendChild(element("time", "users-activity-time", dateLabel(entry.created_at)));
        return item;
    }

    function installStyles() {
        if (document.querySelector("link[data-users-activity-styles]")) return;
        const link = document.createElement("link");
        link.rel = "stylesheet";
        link.href = "/css/users-activity.css";
        link.dataset.usersActivityStyles = "true";
        document.head.appendChild(link);
    }

    function mount(table, base) {
        const scrollArea = table.closest(".relative.min-h-0.flex-1.overflow-auto");
        const tableCard = table.closest(".adm-card");
        if (!scrollArea || !tableCard) return;
        if (scrollArea.querySelector("[data-users-activity-feed]")) return;

        const section = element("section", "users-activity-feed");
        section.dataset.usersActivityFeed = "true";
        const heading = element("div", "users-activity-heading");
        heading.append(
            element("h2", "users-activity-title", "Activity log"),
            element("p", "users-activity-subtitle", "Recent actions performed by all users")
        );
        const content = element("div", "users-activity-card");
        const status = element("p", "users-activity-status", "Loading activity…");
        const list = element("ol", "users-activity-list");
        const pagination = element("div", "users-activity-pagination");
        const pageSizeControl = element("label", "users-activity-page-size-control");
        pageSizeControl.appendChild(element("span", "", "Per page"));
        const pageSizeSelect = element("select", "users-activity-page-size");
        [10, 25, 50, 100].forEach((size) => {
            const option = element("option", "", String(size));
            option.value = String(size);
            if (size === 10) option.selected = true;
            pageSizeSelect.appendChild(option);
        });
        pageSizeControl.appendChild(pageSizeSelect);
        const actorControl = element("label", "users-activity-actor-control");
        actorControl.appendChild(element("span", "", "Whom"));
        const actorSelect = element("select", "users-activity-actor-select");
        const allActors = element("option", "", "All actors");
        allActors.value = "";
        actorSelect.appendChild(allActors);
        actorControl.appendChild(actorSelect);
        const actors = new Set();
        const previous = element("button", "users-activity-page-button", "Previous");
        const pageLabel = element("span", "users-activity-page-label", "Page 1");
        const next = element("button", "users-activity-page-button", "Next");
        previous.type = next.type = "button";
        previous.disabled = true;
        next.disabled = true;
        pagination.append(actorControl, pageSizeControl, previous, pageLabel, next);
        content.append(status, list, pagination);
        section.append(heading, content);
        tableCard.insertAdjacentElement("afterend", section);

        const starts = [null];
        let currentPage = 0;
        let loading = false;
        let requestID = 0;
        let nextCursor = null;
        let pageSize = 10;

        function rememberActors(entries) {
            entries.forEach((entry) => {
                const name = String(entry.user_name || "").trim();
                if (!name || actors.has(name)) return;
                actors.add(name);
                const option = element("option", "", name);
                option.value = name;
                actorSelect.appendChild(option);
            });
        }

        async function load() {
            if (loading) return;
            loading = true;
            pageSizeSelect.disabled = true;
            actorSelect.disabled = true;
            const id = ++requestID;
            previous.disabled = currentPage === 0;
            next.disabled = true;
            status.hidden = false;
            status.textContent = "Loading activity…";
            list.replaceChildren();
            try {
                const entries = [];
                let cursor = starts[currentPage];
                let hasMore = false;
                let requestIndex = 0;

                while (entries.length < pageSize && requestIndex < 1000) {
                    requestIndex++;
                    const query = new URLSearchParams();
                    if (cursor != null) query.set("before", String(cursor));
                    const response = await fetch(base + "/api/activity?" + query.toString(), {
                        credentials: "same-origin",
                        headers: { Accept: "application/json" }
                    });
                    if (!response.ok) throw new Error("HTTP " + response.status);
                    const result = await response.json();
                    if (id !== requestID) return;

                    const batch = Array.isArray(result.data) ? result.data : [];
                    rememberActors(batch);
                    const selectedActor = actorSelect.value;
                    const visibleBatch = selectedActor
                        ? batch.filter((entry) => String(entry.user_name || "") === selectedActor)
                        : batch;
                    const remaining = pageSize - entries.length;
                    if (visibleBatch.length > remaining) {
                        entries.push(...visibleBatch.slice(0, remaining));
                        hasMore = true;
                        cursor = entries[entries.length - 1]?.id ?? null;
                        break;
                    }

                    entries.push(...visibleBatch);
                    cursor = result.next == null ? null : result.next;
                    hasMore = cursor != null;
                    if (!batch.length || !hasMore) break;
                }

                if (id !== requestID) return;
                nextCursor = hasMore ? cursor : null;
                if (!entries.length) {
                    status.textContent = actorSelect.value
                        ? "No activity found for this actor."
                        : (currentPage === 0 ? "No activity has been recorded yet." : "No more activity.");
                } else {
                    status.hidden = true;
                    entries.forEach((entry) => list.appendChild(renderEntry(entry)));
                }
                pageLabel.textContent = "Page " + (currentPage + 1);
                previous.disabled = currentPage === 0;
                next.disabled = nextCursor == null;
            } catch (error) {
                if (id !== requestID) return;
                status.textContent = "Unable to load the activity log. Refresh the page to try again.";
                console.error("Could not load the admin activity feed", error);
            } finally {
                if (id === requestID) {
                    loading = false;
                    pageSizeSelect.disabled = false;
                    actorSelect.disabled = false;
                }
            }
        }

        previous.addEventListener("click", () => {
            if (loading || currentPage === 0) return;
            currentPage--;
            load();
        });
        next.addEventListener("click", () => {
            if (loading || nextCursor == null) return;
            starts.push(nextCursor);
            currentPage++;
            load();
        });
        actorSelect.addEventListener("change", () => {
            starts.splice(0, starts.length, null);
            currentPage = 0;
            nextCursor = null;
            load();
        });
        pageSizeSelect.addEventListener("change", () => {
            const selectedSize = Number(pageSizeSelect.value);
            if (![10, 25, 50, 100].includes(selectedSize) || selectedSize === pageSize) return;
            pageSize = selectedSize;
            starts.splice(0, starts.length, null);
            currentPage = 0;
            nextCursor = null;
            load();
        });
        load();
    }

    function sync() {
        const match = window.location.pathname.replace(/\/$/, "").match(pagePattern);
        if (!match) {
            document.querySelectorAll("[data-users-activity-feed]").forEach((node) => node.remove());
            activeRoot = null;
            return;
        }
        const base = match[1];
        if (activeRoot !== base) activeRoot = base;
        const table = [...document.querySelectorAll("table[aria-label]")].find((node) =>
            node.getAttribute("aria-label") === "Users"
        );
        if (!table) return;
        installStyles();
        mount(table, base);
    }

    observer = new MutationObserver(sync);
    observer.observe(document.documentElement, { childList: true, subtree: true });
    window.addEventListener("popstate", sync);
    sync();
})();