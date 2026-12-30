import React from "react";
import { renderToString } from "react-dom/server";
import { App } from "./App";
import { parseThemeCookie } from "./theme";
import type { PublicShareMetadata, SharePortalSSRState, UnlockedShareRoom } from "./types";

interface RenderContext {
  url: string;
  cookieHeader: string;
  apiBaseUrl: string;
}

export async function render(ctx: RenderContext) {
  const parsed = new URL(ctx.url, "http://localhost");
  const match = parsed.pathname.match(/^\/s\/([^/]+)/);
  const token = match ? decodeURIComponent(match[1]) : "";

  let metadata: PublicShareMetadata | null = null;
  let unlocked = false;
  let room: UnlockedShareRoom | null = null;
  let notFound = false;

  if (token) {
    try {
      const res = await fetch(`${ctx.apiBaseUrl}/api/public/shares/${encodeURIComponent(token)}`, {
        headers: ctx.cookieHeader ? { cookie: ctx.cookieHeader } : {},
      });
      if (res.status === 404) {
        notFound = true;
      } else if (res.ok) {
        const payload = (await res.json()) as {
          metadata: PublicShareMetadata;
          unlocked: boolean;
          room?: UnlockedShareRoom;
        };
        metadata = payload.metadata;
        unlocked = payload.unlocked;
        room = payload.room || null;
      }
    } catch {
      // fallback to client fetch after hydration
    }
  }

  const theme = parseThemeCookie(ctx.cookieHeader);

  const initialState: SharePortalSSRState = {
    url: ctx.url,
    token,
    theme,
    metadata,
    unlocked,
    room,
    notFound,
  };

  const html = renderToString(<App initialState={initialState} />);
  const title = metadata
    ? `${metadata.procurementTitle} (${metadata.procurementCode}) — ${metadata.organizationName} Client Data Room`
    : "Client Procurement Data Room";

  return {
    head: `<title>${title}</title>`,
    html,
    theme,
    initialState,
  };
}
