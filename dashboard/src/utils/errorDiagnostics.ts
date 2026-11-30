/** Local diagnostics only; never uploads browser errors or request payloads. */
export interface ClientDiagnostic {
  timestamp: number;
  text: string;
}

const records: ClientDiagnostic[] = [];

function redact(text: string): string {
  return text
    .replace(
      /([?&](?:token|access_token|api_key|ticket)=)[^\s&"']+/gi,
      "$1[redacted]",
    )
    .replace(/\bBearer\s+[^\s,"']+/gi, "Bearer [redacted]")
    .replace(/mosswork-device\.[\w.-]+/g, "mosswork-device.[redacted]")
    .replace(
      /(\b(?:password|api[_-]?key|access_token|refresh_token|client_secret|credential|token)\b["']?\s*[:=]\s*["']?)[^\s,"'}&]+/gi,
      "$1[redacted]",
    );
}

function describe(value: unknown, seen = new Set<unknown>()): string {
  if (value instanceof Error) {
    if (seen.has(value)) return "[circular cause]";
    seen.add(value);
    const cause = "cause" in value ? value.cause : undefined;
    return `${value.stack || `${value.name}: ${value.message}`}${
      cause ? `\nCaused by: ${describe(cause, seen)}` : ""
    }`;
  }
  try {
    return typeof value === "string" ? value : JSON.stringify(value);
  } catch {
    return String(value);
  }
}

export function clientDiagnostics(): ClientDiagnostic[] {
  return [...records].reverse();
}

export function installClientDiagnostics(): void {
  const original = console.error.bind(console);
  console.error = (...args: unknown[]) => {
    const text = redact(args.map((value) => describe(value)).join("\n"));
    records.push({ timestamp: Date.now(), text: text.slice(-256 * 1024) });
    if (records.length > 200) records.shift();
    original(text);
  };
  window.addEventListener("error", (event) => {
    console.error(
      "[WindowError]",
      event.error || `${event.message} ${event.filename}:${event.lineno}`,
    );
  });
}
