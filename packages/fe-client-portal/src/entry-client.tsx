import React from "react";
import { hydrateRoot } from "react-dom/client";
import { App } from "./App";
import type { SharePortalSSRState } from "./types";
import "./styles.css";

declare global {
  interface Window {
    __INITIAL_STATE__?: SharePortalSSRState;
  }
}

const initialState: SharePortalSSRState = window.__INITIAL_STATE__ || {
  url: window.location.pathname,
  token: "",
  metadata: null,
  unlocked: false,
  room: null,
  notFound: false,
};

hydrateRoot(document.getElementById("root")!, <App initialState={initialState} />);
