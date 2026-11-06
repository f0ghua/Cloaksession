/** Extract the port from a URL without throwing on malformed input.
 *  Defensive: a malformed mcpHttpUrl must degrade to an empty string,
 *  never crash the renderer (Settings/TopBar render it inline). */
export function urlPort(url: string | null | undefined): string {
  if (!url) return "";
  try {
    return new URL(url).port;
  } catch {
    // Best-effort fallback: the port is the text after the final ':',
    // accounting for a bracketed IPv6 host ("[::1]:7777").
    const tail = url.split("]").pop() ?? "";
    const index = tail.lastIndexOf(":");
    return index >= 0 ? tail.slice(index + 1) : "";
  }
}
