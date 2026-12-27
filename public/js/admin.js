// Custom fields for the Tungsten admin panel.
(() => {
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
})();
