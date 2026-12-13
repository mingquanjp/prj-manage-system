import React from "react"
import ReactDOM from "react-dom/client"
import { BrowserRouter, createBrowserRouter, RouterProvider } from "react-router"
import { authMode } from "./features/session/mode"
import App from "./App"
import "./index.css"

let application = (
  <BrowserRouter>
    <App />
  </BrowserRouter>
)
if (authMode(import.meta.env.VITE_AUTH_MODE) === "server") {
  const router = createBrowserRouter([{ path: "*", element: <App /> }])
  application = <RouterProvider router={router} />
}

ReactDOM.createRoot(document.getElementById("root")!).render(
  <React.StrictMode>{application}</React.StrictMode>,
)
