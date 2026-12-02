import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import { translate } from "../../lib/i18n";
import { GroupRow } from "./GroupRow";
import type { ToolCallPair } from "./toolParts";

function pair(id: string, name: string, done: boolean): ToolCallPair {
  return {
    call: { type: "toolCall", id, name, arguments: { path: "a.go" } },
    result: done
      ? { type: "toolResult", id, content: "ok", isError: false }
      : undefined,
  };
}

describe("GroupRow", () => {
  it("renders a single call as a plain tool row", () => {
    render(
      <GroupRow group={{ bucket: "explore", pairs: [pair("c1", "read", true)] }} />,
    );
    expect(screen.getByRole("button", { name: /read/ })).toBeInTheDocument();
    expect(
      screen.queryByRole("button", {
        name: new RegExp(translate("zh-CN", "transcript.group.explore")),
      }),
    ).toBeNull();
  });

  it("collapses multiple calls and expands on click", async () => {
    render(
      <GroupRow
        group={{
          bucket: "explore",
          pairs: [pair("c1", "read", true), pair("c2", "grep", true)],
        }}
      />,
    );
    const groupButton = screen.getByRole("button", {
      name: new RegExp(translate("zh-CN", "transcript.group.explore")),
    });
    expect(groupButton).toHaveAttribute("aria-expanded", "false");
    expect(screen.queryByRole("button", { name: /grep/ })).toBeNull();

    await userEvent.click(groupButton);

    expect(groupButton).toHaveAttribute("aria-expanded", "true");
    expect(screen.getByRole("button", { name: /read/ })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: /grep/ })).toBeInTheDocument();
  });
});
