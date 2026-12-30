/* Sends a framed sign-in response to the top-level login page.
 * The login path is read from data-login so this file needs no inline script.
 */
(function () {
  "use strict";

  var script = document.currentScript;
  var login = script && script.getAttribute("data-login");
  if (!login || login.charAt(0) !== "/" || login.charAt(1) === "/") return;
  var target = window.top || window;
  target.location.replace(login);
})();
