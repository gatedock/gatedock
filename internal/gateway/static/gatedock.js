/* GateDock Console helper for server-rendered Docked Apps.
 *
 * Apps opt in with one script tag; the Gateway does not inject this file:
 *   <script src="/_gatedock/gatedock.js"></script>
 *
 * Optional same-origin window.open shim:
 *   <script src="/_gatedock/gatedock.js" data-shim-window-open></script>
 *
 * Talks to the Web Console with postMessage and checks event.origin on every
 * message. When the page is not inside the Console, openWindow falls back to
 * a normal browser tab.
 */
(function () {
  "use strict";

  var SOURCE = "gatedock";
  var CONSOLE_SOURCE = "gatedock-console";
  var origin = window.location.origin;
  var pending = Object.create(null);
  var seq = 0;

  function inConsole() {
    try {
      return window.parent && window.parent !== window;
    } catch (e) {
      return false;
    }
  }

  function postToConsole(payload) {
    if (!inConsole()) return;
    window.parent.postMessage(payload, origin);
  }

  function normalizePath(path) {
    if (typeof path !== "string" || !path) return "";
    try {
      var url = new URL(path, window.location.href);
      if (url.origin !== origin) return "";
      return url.pathname + url.search + url.hash;
    } catch (e) {
      return "";
    }
  }

  function openWindow(path, opts) {
    opts = opts || {};
    var resolved = normalizePath(path);
    if (!resolved) {
      return Promise.reject(new Error("openWindow requires a same-origin path"));
    }
    if (!inConsole()) {
      window.open(resolved, "_blank", "noopener");
      return Promise.resolve({ changed: false });
    }
    var id = "gdjs-" + ++seq + "-" + Date.now();
    return new Promise(function (resolve) {
      pending[id] = resolve;
      postToConsole({
        source: SOURCE,
        type: "openWindow",
        id: id,
        path: resolved,
        size: opts.size || "medium",
        modal: !!opts.modal,
      });
    });
  }

  function closeWindow(opts) {
    opts = opts || {};
    postToConsole({
      source: SOURCE,
      type: "closeWindow",
      changed: !!opts.changed,
    });
  }

  function setDirty(dirty) {
    postToConsole({
      source: SOURCE,
      type: "setDirty",
      dirty: dirty !== false,
    });
  }

  function setTitle(title) {
    postToConsole({
      source: SOURCE,
      type: "setTitle",
      title: title == null ? "" : String(title),
    });
  }

  window.addEventListener("message", function (event) {
    if (event.origin !== origin) return;
    var data = event.data;
    if (!data || data.source !== CONSOLE_SOURCE) return;
    if (data.type === "windowClosed" && data.id && pending[data.id]) {
      var resolve = pending[data.id];
      delete pending[data.id];
      resolve({ changed: !!(data.result && data.result.changed) });
    }
  });

  document.addEventListener("keydown", function (event) {
    if (event.key !== "Escape" || !inConsole()) return;
    postToConsole({ source: SOURCE, type: "escape" });
  });

  var PREF_KEY_RE = /^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$/;

  function appIdFromPath() {
    var match = window.location.pathname.match(/(?:^|\/)apps\/([^/]+)/);
    return match ? decodeURIComponent(match[1]) : "";
  }

  function preferenceURL(key) {
    var namespace = appIdFromPath();
    if (!namespace) {
      return Promise.reject(new Error("preferences require a Docked App path"));
    }
    if (!PREF_KEY_RE.test(namespace) || !PREF_KEY_RE.test(key)) {
      return Promise.reject(new Error("invalid preference key"));
    }
    return Promise.resolve(
      "/api/me/preferences/" + encodeURIComponent(namespace) + "/" + encodeURIComponent(key),
    );
  }

  function preferenceGet(key) {
    return preferenceURL(key).then(function (url) {
      return fetch(url, {
        credentials: "same-origin",
        headers: { Accept: "application/json" },
      }).then(function (res) {
        if (res.status === 404) return undefined;
        if (!res.ok) throw new Error("preference get failed: " + res.status);
        return res.json().then(function (body) {
          return body && body.value;
        });
      });
    });
  }

  function preferenceSet(key, value) {
    return preferenceURL(key).then(function (url) {
      return fetch(url, {
        method: "PUT",
        credentials: "same-origin",
        headers: { Accept: "application/json", "Content-Type": "application/json" },
        body: JSON.stringify(value),
      }).then(function (res) {
        if (!res.ok) throw new Error("preference set failed: " + res.status);
        return res.json().then(function (body) {
          return body && body.value;
        });
      });
    });
  }

  function preferenceDelete(key) {
    return preferenceURL(key).then(function (url) {
      return fetch(url, {
        method: "DELETE",
        credentials: "same-origin",
        headers: { Accept: "application/json" },
      }).then(function (res) {
        if (res.status === 404) return;
        if (!res.ok) throw new Error("preference delete failed: " + res.status);
      });
    });
  }

  var api = {
    openWindow: openWindow,
    closeWindow: closeWindow,
    setDirty: setDirty,
    setTitle: setTitle,
    preferences: {
      get: preferenceGet,
      set: preferenceSet,
      delete: preferenceDelete,
    },
  };
  window.gatedock = api;

  var script = document.currentScript;
  if (script && script.hasAttribute("data-shim-window-open")) {
    var nativeOpen = window.open.bind(window);
    window.open = function (url, target, features) {
      if (url && inConsole()) {
        var resolved = normalizePath(String(url));
        if (resolved && resolved.indexOf("/apps/") === 0) {
          openWindow(resolved, {});
          return null;
        }
      }
      return nativeOpen(url, target, features);
    };
  }
})();
