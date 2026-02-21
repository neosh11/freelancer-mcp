(function () {
  const h = React.createElement;
  const useEffect = React.useEffect;
  const useMemo = React.useMemo;
  const useState = React.useState;

  function Card(props) {
    return h("section", { className: "card" }, props.children);
  }

  function Notice(props) {
    if (!props.message) {
      return null;
    }
    const className = props.variant === "error" ? "notice noticeError" : "notice noticeSuccess";
    return h("div", { className }, props.message);
  }

  function MetaRow(props) {
    return h("div", { className: "metaRow" }, [
      h("span", { key: "l", className: "metaLabel" }, props.label),
      h("span", { key: "v", className: "metaValue" }, props.value),
    ]);
  }

  function toggleInList(values, value) {
    const set = new Set(values || []);
    if (set.has(value)) {
      set.delete(value);
    } else {
      set.add(value);
    }
    return Array.from(set).sort();
  }

  function listEqual(a, b) {
    const left = (a || []).slice().sort();
    const right = (b || []).slice().sort();
    if (left.length !== right.length) {
      return false;
    }
    for (let i = 0; i < left.length; i += 1) {
      if (left[i] !== right[i]) {
        return false;
      }
    }
    return true;
  }

  async function requestJSON(path, options) {
    const response = await fetch(path, options);
    const text = await response.text();
    let payload = {};
    if (text) {
      try {
        payload = JSON.parse(text);
      } catch (_) {
        payload = {};
      }
    }
    if (!response.ok) {
      const message = typeof payload.error === "string" && payload.error ? payload.error : "Request failed.";
      throw new Error(message);
    }
    return payload;
  }

  function SettingsApp() {
    const [loading, setLoading] = useState(true);
    const [saving, setSaving] = useState(false);
    const [loadError, setLoadError] = useState("");
    const [saveError, setSaveError] = useState("");
    const [successMessage, setSuccessMessage] = useState("");
    const [payload, setPayload] = useState(null);
    const [form, setForm] = useState({ base_url: "", blocked_tools: [] });
    const [snapshot, setSnapshot] = useState({ base_url: "", blocked_tools: [] });

    const applyPayload = function (nextPayload) {
      const settings = nextPayload.settings || {};
      const nextForm = {
        base_url: typeof settings.base_url === "string" ? settings.base_url : "",
        blocked_tools: Array.isArray(settings.blocked_tools) ? settings.blocked_tools.slice().sort() : [],
      };
      setPayload(nextPayload);
      setForm(nextForm);
      setSnapshot(nextForm);
    };

    const load = async function () {
      setLoading(true);
      setLoadError("");
      try {
        const nextPayload = await requestJSON("/api/settings", {
          method: "GET",
          headers: {
            Accept: "application/json",
          },
        });
        applyPayload(nextPayload);
      } catch (error) {
        setLoadError(error.message || "Failed to load settings.");
      } finally {
        setLoading(false);
      }
    };

    useEffect(function () {
      load();
    }, []);

    const locked = payload && payload.locks ? payload.locks : {};
    const tools = payload && Array.isArray(payload.available_tools) ? payload.available_tools : [];
    const blockedSet = new Set(form.blocked_tools || []);

    const dirty = useMemo(function () {
      return !(
        snapshot.base_url === form.base_url &&
        listEqual(snapshot.blocked_tools, form.blocked_tools)
      );
    }, [form, snapshot]);

    const onBaseURLChange = function (event) {
      const value = event.target.value;
      setForm(function (previous) {
        return {
          base_url: value,
          blocked_tools: previous.blocked_tools,
        };
      });
    };

    const onToggleTool = function (name) {
      setForm(function (previous) {
        return {
          base_url: previous.base_url,
          blocked_tools: toggleInList(previous.blocked_tools, name),
        };
      });
    };

    const onSave = async function (event) {
      event.preventDefault();
      if (!dirty || saving) {
        return;
      }

      setSaving(true);
      setSaveError("");
      setSuccessMessage("");

      try {
        const nextPayload = await requestJSON("/api/settings", {
          method: "PUT",
          headers: {
            "Content-Type": "application/json",
            Accept: "application/json",
          },
          body: JSON.stringify({
            base_url: form.base_url,
            blocked_tools: form.blocked_tools,
          }),
        });
        applyPayload(nextPayload);
        setSuccessMessage("Saved shared settings.");
      } catch (error) {
        setSaveError(error.message || "Save failed.");
      } finally {
        setSaving(false);
      }
    };

    if (loading && !payload) {
      return h("div", { className: "loadingWrap" }, "Loading shared settings...");
    }

    return h("main", { className: "page" }, [
      h("header", { key: "header", className: "header" }, [
        h("h1", { key: "title", className: "title" }, "freelancer-mcp shared settings"),
        h(
          "p",
          { key: "subtitle", className: "subtitle" },
          "These settings are shared across all local freelancer-mcp instances."
        ),
      ]),
      h(Notice, { key: "load-error", variant: "error", message: loadError }),
      h(Notice, { key: "save-error", variant: "error", message: saveError }),
      h(Notice, { key: "save-success", variant: "success", message: successMessage }),
      h(Card, { key: "meta" }, [
        h("div", { key: "meta-grid", className: "metaGrid" }, [
          h(MetaRow, {
            key: "meta-dir",
            label: "Config directory",
            value: payload && payload.config_dir ? payload.config_dir : "",
          }),
          h(MetaRow, {
            key: "meta-file",
            label: "Settings file",
            value: payload && payload.settings_path ? payload.settings_path : "",
          }),
        ]),
        h("div", { key: "meta-badges", className: "badges", style: { marginTop: "12px" } }, [
          h(
            "span",
            {
              key: "pat-badge",
              className:
                payload && payload.token && payload.token.configured ? "badge badgeOk" : "badge badgeWarn",
            },
            payload && payload.token && payload.token.configured
              ? "PAT configured"
              : "PAT missing (set FREELANCER_PAT or FLN_PAT)"
          ),
          h(
            "span",
            { key: "updated-badge", className: "badge badgeWarn" },
            "Last update: " +
              (payload && payload.settings && payload.settings.updated_at_utc
                ? payload.settings.updated_at_utc
                : "n/a")
          ),
        ]),
      ]),
      h(
        "form",
        {
          key: "form",
          id: "settings-form",
          onSubmit: onSave,
        },
        [
          h(Card, { key: "base" }, [
            h("label", { htmlFor: "base_url", className: "fieldLabel", key: "base-label" }, "API base URL"),
            h("input", {
              id: "base_url",
              className: "input",
              type: "text",
              value: form.base_url,
              disabled: !!locked.base_url || saving,
              onChange: onBaseURLChange,
            }),
            h(
              "p",
              { key: "base-help", className: "help" },
              "Use https://www.freelancer-sandbox.com for sandbox testing."
            ),
          ]),
          h(Card, { key: "tools" }, [
            h("label", { className: "fieldLabel", key: "tools-label" }, "Blocked tools (server-enforced)"),
            h(
              "p",
              { className: "help", key: "tools-help" },
              "Blocked tools cannot be executed by any connected agent instance."
            ),
            h(
              "div",
              { className: "toolsGrid", key: "tools-grid" },
              tools.map(function (name) {
                return h("label", { key: name, className: "toolItem" }, [
                  h("input", {
                    key: name + "-cb",
                    type: "checkbox",
                    checked: blockedSet.has(name),
                    disabled: !!locked.blocked_tools || saving,
                    onChange: function () {
                      onToggleTool(name);
                    },
                  }),
                  h("span", { key: name + "-label" }, name),
                ]);
              })
            ),
          ]),
          h(Card, { key: "locked" }, [
            h("label", { className: "fieldLabel", key: "locked-label" }, "Locked settings"),
            h(
              "p",
              { className: "help", key: "locked-help" },
              payload && payload.settings && payload.settings.locked_settings && payload.settings.locked_settings.length > 0
                ? payload.settings.locked_settings.join(", ")
                : "None"
            ),
          ]),
        ]
      ),
      h("div", { key: "save-bar", className: "saveBar" }, [
        h(
          "button",
          {
            key: "reload",
            type: "button",
            className: "btn",
            disabled: loading || saving,
            onClick: load,
          },
          loading ? "Reloading..." : "Reload"
        ),
        h(
          "button",
          {
            key: "save",
            type: "submit",
            form: "settings-form",
            className: "btn btnPrimary",
            disabled: saving || !dirty,
          },
          saving ? "Saving..." : "Save shared settings"
        ),
      ]),
    ]);
  }

  const rootElement = document.getElementById("root");
  if (!rootElement) {
    return;
  }

  ReactDOM.createRoot(rootElement).render(h(SettingsApp));
})();
