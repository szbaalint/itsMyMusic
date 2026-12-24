import React from "react";
import { createRoot } from "react-dom/client";
import "./style.css";
import { App } from "./App.jsx";
import { setLanguage } from "./i18n.js";

async function start() {
  let language;
  try {
    language = (await window.go.main.Desktop.Preferences()).Language;
  } catch (error) {
    console.warn(error);
  }
  setLanguage(language);
  createRoot(document.getElementById("root")).render(<App />);
}
start();
