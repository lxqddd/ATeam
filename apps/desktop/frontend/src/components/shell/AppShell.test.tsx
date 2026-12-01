import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { createMemoryRouter, RouterProvider } from "react-router-dom";
import { describe, expect, it } from "vitest";
import { AppShell } from "./AppShell";
import { useUiStore } from "../../stores/ui";

function renderAt(path: string) {
  const router = createMemoryRouter(
    [
      {
        element: <AppShell />,
        children: [
          { path: "/agents", element: <div>agents-page</div> },
          { path: "/chat", element: <div>chat-page</div> },
          { path: "/models", element: <div>models-page</div> },
          { path: "/settings", element: <div>settings-page</div> },
        ],
      },
    ],
    { initialEntries: [path] },
  );
  render(<RouterProvider router={router} />);
  return router;
}

describe("AppShell", () => {
  it("renders navigation entries", () => {
    renderAt("/chat");
    expect(screen.getByRole("link", { name: "Agents" })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Chat" })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Models" })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Settings" })).toBeInTheDocument();
  });

  it("toggles the side panel and persists the state", async () => {
    const user = userEvent.setup();
    renderAt("/chat");

    expect(screen.getByTestId("side-panel")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "收起侧栏" }));

    expect(screen.queryByTestId("side-panel")).not.toBeInTheDocument();
    expect(localStorage.getItem("ateam.sidebar.collapsed")).toBe("1");
  });

  it("navigates to settings sections and highlights the active one", async () => {
    const user = userEvent.setup();
    useUiStore.setState({ panelCollapsed: false });
    const router = renderAt("/settings");

    expect(screen.getByRole("button", { name: "外观" })).toHaveAttribute(
      "aria-current",
      "true",
    );

    await user.click(screen.getByRole("button", { name: "诊断" }));
    expect(router.state.location.hash).toBe("#diagnostics");
    expect(screen.getByRole("button", { name: "诊断" })).toHaveAttribute(
      "aria-current",
      "true",
    );
    expect(screen.getByRole("button", { name: "外观" })).not.toHaveAttribute(
      "aria-current",
    );
  });
});
