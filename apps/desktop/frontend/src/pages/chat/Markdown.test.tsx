import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { Collapsible, CopyButton, Markdown } from "./Markdown";

const writeText = vi.fn().mockResolvedValue(undefined);

beforeEach(() => {
  writeText.mockClear();
  Object.defineProperty(navigator, "clipboard", {
    configurable: true,
    value: { writeText },
  });
});

describe("Markdown", () => {
  it("copies code block content", async () => {
    render(<Markdown content={"```js\nconst x = 1;\n```"} />);
    await userEvent.click(screen.getByRole("button", { name: "复制代码" }));
    expect(writeText).toHaveBeenCalledWith("const x = 1;");
  });
});

describe("CopyButton", () => {
  it("copies text and shows feedback", async () => {
    render(<CopyButton text="hello" />);
    await userEvent.click(screen.getByRole("button", { name: "复制" }));
    expect(writeText).toHaveBeenCalledWith("hello");
    expect(await screen.findByText("已复制")).toBeInTheDocument();
  });
});

describe("Collapsible", () => {
  it("expands and collapses long content", async () => {
    render(
      <Collapsible content={"x".repeat(2500)}>
        <p>long body</p>
      </Collapsible>,
    );
    expect(screen.getByText("long body")).toBeInTheDocument();
    await userEvent.click(screen.getByRole("button", { name: "展开全文" }));
    expect(screen.getByRole("button", { name: "收起" })).toBeInTheDocument();
  });

  it("renders short content without a toggle", () => {
    render(
      <Collapsible content="short">
        <p>short body</p>
      </Collapsible>,
    );
    expect(screen.getByText("short body")).toBeInTheDocument();
    expect(screen.queryByRole("button")).toBeNull();
  });
});
