import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";

const mocks = vi.hoisted(() => ({
  sendMessage: vi.fn(),
  stopMessage: vi.fn(),
}));

vi.mock("../../../bindings/github.com/lxqddd/ATeam/internal/api/chatservice", () => ({
  SendMessage: mocks.sendMessage,
  StopMessage: mocks.stopMessage,
}));

vi.mock("../../lib/events", () => ({
  onMessageCreated: () => () => {},
  onMessageDelta: () => () => {},
  onMessageUpdated: () => () => {},
}));

import { ChatPage } from "./ChatPage";

describe("ChatPage", () => {
  it("sends the draft and clears the input", async () => {
    mocks.sendMessage.mockResolvedValue("user-id");
    const user = userEvent.setup();
    render(<ChatPage />);

    const input = screen.getByPlaceholderText(/发消息/);
    await user.type(input, "hello");
    await user.click(screen.getByRole("button", { name: "发送" }));

    expect(mocks.sendMessage).toHaveBeenCalledWith("hello");
    expect(input).toHaveValue("");
  });
});
