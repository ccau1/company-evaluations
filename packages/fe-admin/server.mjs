import fs from "node:fs/promises";
import path from "node:path";
import { fileURLToPath } from "node:url";
import express from "express";

// Adapted from cns-proxy/packages/management/server.js for React 19 + Vite 6 SSR.
const __dirname = path.dirname(fileURLToPath(import.meta.url));
const isProduction = process.env.NODE_ENV === "production";
const port = Number(process.env.PORT || 5173);
const host = process.env.HOST || "0.0.0.0";
const apiBaseUrl = (process.env.SERVER_API_URL || "http://127.0.0.1:8080").replace(/\/+$/, "");
const clientPortalUrl = (process.env.CLIENT_PORTAL_URL || "http://localhost:5174").replace(/\/+$/, "");

const app = express();

// Proxy /api/* and /healthz to Go hexagonal server (preserving cookies, Set-Cookie, redirects, and downloads)
app.use(["/api", "/healthz"], async (req, res) => {
  try {
    const targetUrl = `${apiBaseUrl}${req.originalUrl}`;
    const headers = {};
    for (const [k, v] of Object.entries(req.headers)) {
      if (!v) continue;
      const lower = k.toLowerCase();
      if (lower === "host" || lower === "connection" || lower === "content-length") continue;
      headers[k] = Array.isArray(v) ? v.join(", ") : v;
    }

    const init = {
      method: req.method,
      headers,
      redirect: "manual",
    };

    if (req.method !== "GET" && req.method !== "HEAD") {
      const chunks = [];
      for await (const chunk of req) chunks.push(chunk);
      if (chunks.length > 0) {
        init.body = Buffer.concat(chunks);
      }
    }

    const upstream = await fetch(targetUrl, init);
    res.status(upstream.status);

    upstream.headers.forEach((value, key) => {
      const lower = key.toLowerCase();
      if (lower === "transfer-encoding" || lower === "content-encoding" || lower === "set-cookie") return;
      res.setHeader(key, value);
    });

    if (typeof upstream.headers.getSetCookie === "function") {
      const setCookies = upstream.headers.getSetCookie();
      if (setCookies && setCookies.length > 0) {
        res.setHeader("set-cookie", setCookies);
      }
    }

    const buf = Buffer.from(await upstream.arrayBuffer());
    res.send(buf);
  } catch (err) {
    res.status(502).json({ error: `Backend API unreachable: ${err.message}` });
  }
});

let vite;
let templateHtml = "";

if (!isProduction) {
  const { createServer } = await import("vite");
  vite = await createServer({
    server: { middlewareMode: true },
    appType: "custom",
    root: __dirname,
  });
  app.use(vite.middlewares);
} else {
  const compression = (await import("compression")).default;
  const sirv = (await import("sirv")).default;
  templateHtml = await fs.readFile(path.resolve(__dirname, "dist/client/index.html"), "utf-8");
  app.use(compression());
  app.use(sirv(path.resolve(__dirname, "dist/client"), { extensions: [] }));
}

function serializeState(obj) {
  return JSON.stringify(obj)
    .replace(/</g, "\\u003c")
    .replace(/>/g, "\\u003e")
    .replace(/&/g, "\\u0026");
}

app.use("*", async (req, res) => {
  try {
    const url = req.originalUrl;
    let template;
    let render;

    if (!isProduction) {
      template = await fs.readFile(path.resolve(__dirname, "index.html"), "utf-8");
      template = await vite.transformIndexHtml(url, template);
      ({ render } = await vite.ssrLoadModule("/src/entry-server.tsx"));
    } else {
      template = templateHtml;
      ({ render } = await import("./dist/server/entry-server.js"));
    }

    const rendered = await render({
      url,
      cookieHeader: req.headers.cookie || "",
      apiBaseUrl,
      clientPortalUrl,
    });

    const allowedThemes = new Set(["light", "sand", "nordic", "dark", "obsidian"]);
    const resolvedTheme = allowedThemes.has(rendered.theme) ? rendered.theme : "dark";
    const html = template
      .replace('data-theme="dark"', `data-theme="${resolvedTheme}"`)
      .replace("<!--app-head-->", rendered.head || "")
      .replace("<!--app-html-->", rendered.html || "")
      .replace(
        "<!--initial-state-->",
        `<script>window.__INITIAL_STATE__=${serializeState(rendered.initialState)};</script>`
      );

    res.status(200).set({ "Content-Type": "text/html; charset=utf-8" }).send(html);
  } catch (err) {
    if (vite) vite.ssrFixStacktrace(err);
    console.error("Admin SSR render error:", err);
    res.status(500).set({ "Content-Type": "text/plain" }).send(`SSR Error: ${err.message}`);
  }
});

app.listen(port, host, () => {
  console.log(`evals-admin Vite SSR (${isProduction ? "production" : "dev"}) listening on http://${host}:${port} -> API ${apiBaseUrl}`);
});
