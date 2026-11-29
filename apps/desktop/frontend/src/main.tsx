import React from "react";
import ReactDOM from "react-dom/client";
import App from "./App";
import { initBackgroundFromStorage } from "./lib/background";
import { initTheme } from "./stores/theme";
import "./styles/main.css";

initTheme();
initBackgroundFromStorage();

ReactDOM.createRoot(document.getElementById("root")!).render(
  <React.StrictMode>
    <App />
  </React.StrictMode>,
);
