import { describe, it, expect, vi, beforeEach } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";
import liff from "@line/liff";
import { LiffProvider, useLiff } from "./LiffProvider";

vi.mock("@line/liff", () => ({
  default: {
    init: vi.fn(),
    isLoggedIn: vi.fn(),
    login: vi.fn(),
    getIDToken: vi.fn(),
  },
}));

function Probe() {
  const { status, token } = useLiff();
  return (
    <div data-testid="probe">
      {status}:{token ?? "no-token"}
    </div>
  );
}

beforeEach(() => vi.clearAllMocks());

describe("LiffProvider", () => {
  it("เข้าสู่สถานะ ready พร้อม token เมื่อ login อยู่แล้ว", async () => {
    vi.mocked(liff.init).mockResolvedValue(undefined);
    vi.mocked(liff.isLoggedIn).mockReturnValue(true);
    vi.mocked(liff.getIDToken).mockReturnValue("real-id-token");

    render(
      <LiffProvider liffId="test-liff-id">
        <Probe />
      </LiffProvider>,
    );

    await waitFor(() =>
      expect(screen.getByTestId("probe")).toHaveTextContent("ready:real-id-token"),
    );
  });

  it("เรียก liff.login() เมื่อยังไม่ล็อกอิน แทนที่จะแสดงหน้าเปล่า", async () => {
    vi.mocked(liff.init).mockResolvedValue(undefined);
    vi.mocked(liff.isLoggedIn).mockReturnValue(false);

    render(
      <LiffProvider liffId="test-liff-id">
        <Probe />
      </LiffProvider>,
    );

    await waitFor(() => expect(liff.login).toHaveBeenCalled());
  });

  it("เข้าสู่สถานะ error เมื่อ liff.init() ล้มเหลว แทนที่จะค้างที่ loading เงียบ ๆ", async () => {
    vi.mocked(liff.init).mockRejectedValue(new Error("init failed"));

    render(
      <LiffProvider liffId="test-liff-id">
        <Probe />
      </LiffProvider>,
    );

    await waitFor(() => expect(screen.getByTestId("probe")).toHaveTextContent("error:"));
  });
});
