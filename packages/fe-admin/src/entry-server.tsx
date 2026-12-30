import React from "react";
import { renderToString } from "react-dom/server";
import { App } from "./App";
import { parseThemeCookie } from "./theme";
import type { AuthConfig, Client, DashboardOverview, SessionEnvelope, SSRInitialState } from "./types";

interface RenderContext {
  url: string;
  cookieHeader: string;
  apiBaseUrl: string;
  clientPortalUrl: string;
}

async function ssrFetch<T>(url: string, cookieHeader: string): Promise<T | null> {
  try {
    const res = await fetch(url, {
      headers: cookieHeader ? { cookie: cookieHeader } : {},
    });
    if (!res.ok) return null;
    return (await res.json()) as T;
  } catch {
    return null;
  }
}

export async function render(ctx: RenderContext) {
  const parsedUrl = new URL(ctx.url, "http://localhost");
  const requestedOrgId = parsedUrl.searchParams.get("orgId") || "";
  const requestedClientId =
    parsedUrl.searchParams.get("clientId") || parsedUrl.searchParams.get("client") || "";

  const [authConfig, session] = await Promise.all([
    ssrFetch<AuthConfig>(`${ctx.apiBaseUrl}/api/auth/config`, ctx.cookieHeader),
    ssrFetch<SessionEnvelope>(
      `${ctx.apiBaseUrl}/api/auth/me${requestedOrgId ? `?orgId=${encodeURIComponent(requestedOrgId)}` : ""}`,
      ctx.cookieHeader
    ),
  ]);

  let clients: Client[] | undefined;
  let dashboard: DashboardOverview | null = null;
  if (session?.activeOrgId) {
    const orgEnc = encodeURIComponent(session.activeOrgId);
    const fetchedClients = await ssrFetch<Client[]>(`${ctx.apiBaseUrl}/api/orgs/${orgEnc}/clients`, ctx.cookieHeader);
    if (fetchedClients) {
      clients = fetchedClients;
    }
    const validClientId =
      requestedClientId && (!clients || clients.some((c) => c.id === requestedClientId)) ? requestedClientId : "";

    if (parsedUrl.pathname === "/" || parsedUrl.pathname === "") {
      const dashQs = validClientId ? `?clientId=${encodeURIComponent(validClientId)}` : "";
      dashboard = await ssrFetch<DashboardOverview>(
        `${ctx.apiBaseUrl}/api/orgs/${orgEnc}/dashboard${dashQs}`,
        ctx.cookieHeader
      );
    }
  }

  const theme = parseThemeCookie(ctx.cookieHeader);

  const initialState: SSRInitialState = {
    url: ctx.url,
    clientPortalUrl: ctx.clientPortalUrl,
    theme,
    authConfig: authConfig || { localEnabled: true, providers: [] },
    session,
    clients,
    dashboard,
  };

  const html = renderToString(<App initialState={initialState} />);
  const orgTitle = session?.organizations.find((o) => o.id === session.activeOrgId)?.name || "Procurement AI Control Plane";

  return {
    head: `<title>${orgTitle} — Procurement & Vendor Evaluation Suite</title>`,
    html,
    theme,
    initialState,
  };
}
