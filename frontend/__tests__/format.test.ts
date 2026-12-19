import { describe, expect, it } from "bun:test";
import {
  formatDate,
  formatDateTime,
  formatFileSize,
  formatHostname,
  toSafeExternalUrl,
} from "@/lib/format";

describe("format utilities", () => {
  it("returns dash for empty or invalid dates", () => {
    expect(formatDate(undefined)).toBe("-");
    expect(formatDate("invalid-date")).toBe("-");
    expect(formatDateTime(undefined)).toBe("-");
    expect(formatDateTime("not-a-date")).toBe("-");
  });

  it("formats valid ISO dates", () => {
    expect(formatDate("2026-01-15T10:30:00Z")).not.toBe("-");
    expect(formatDateTime("2026-01-15T10:30:00Z")).not.toBe("-");
  });

  it("extracts hostname and strips www prefix", () => {
    expect(formatHostname("https://www.nextjs.org/docs")).toBe("nextjs.org");
    expect(formatHostname("https://daisyui.com/components")).toBe("daisyui.com");
    expect(formatHostname("not-a-url")).toBe("Referensi Eksternal");
  });

  it("formats file sizes across B, KB, and MB", () => {
    expect(formatFileSize(512)).toBe("512 B");
    expect(formatFileSize(2048)).toBe("2.0 KB");
    expect(formatFileSize(5 * 1024 * 1024)).toBe("5.0 MB");
  });

  it("allows only http/https URLs in toSafeExternalUrl", () => {
    expect(toSafeExternalUrl("https://go.dev/doc/")).toBe("https://go.dev/doc/");
    expect(toSafeExternalUrl("http://example.com/path")).toBe(
      "http://example.com/path"
    );
    expect(toSafeExternalUrl("javascript:alert(1)")).toBe(null);
    expect(toSafeExternalUrl("data:text/html,<script>alert(1)</script>")).toBe(
      null
    );
    expect(toSafeExternalUrl("not-a-url")).toBe(null);
  });
});
