import { request } from "../request";

export interface ServerDiagnostic {
  diagnostic_id: string;
  request_id: string;
  timestamp: number;
  logger: string;
  level: string;
  text: string;
  truncated: boolean;
}

export const getErrorDiagnostics = () =>
  request<ServerDiagnostic[]>("/health/errors");
