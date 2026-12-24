"use strict";

const path = require("node:path");

const apps = Object.freeze(["admin", "ads", "developer", "sandbox", "seller", "studio", "web", "webapp"]);

function serverPath(app) {
  if (!apps.includes(app)) throw new Error("Invalid frontend application");
  return path.join(__dirname, "apps", app, "server.js");
}

function healthPath(app) {
  serverPath(app);
  return ["admin", "webapp"].includes(app) ? "/login" : "/";
}

module.exports = { apps, serverPath, healthPath };

if (require.main === module) {
  if (process.argv[2] === "--health") {
    const route = healthPath(process.env.APP_NAME);
    fetch("http://127.0.0.1:" + (process.env.PORT || "3000") + route, {
      redirect: "manual",
      signal: AbortSignal.timeout(4000),
    }).then(response => process.exit(response.status >= 200 && response.status < 400 ? 0 : 1))
      .catch(() => process.exit(1));
  } else {
    require(serverPath(process.env.APP_NAME));
  }
}
