import React from "react";
import { hydrateRoot } from "react-dom/client";
import { App } from "./App";
import type { SSRInitialState } from "./types";
import "./styles.css";

declare global {
  interface Window {
    __INITIAL_STATE__?: SSRInitialState;
  }
}

const initialState: SSRInitialState = window.__INITIAL_STATE__ || {
  url: window.location.pathname + window.location.search,
  clientPortalUrl: "http://localhost:5174",
  authConfig: { localEnabled: true, providers: [] },
  session: null,
  dashboard: null,
};

hydrateRoot(document.getElementById("root")!, <App initialState={initialState} />);
