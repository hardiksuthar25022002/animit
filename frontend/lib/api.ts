export type User = {
  id: string;
  email: string;
  name: string;
  createdAt: string;
};

export type ApiErrorBody = {
  error?: {
    code?: string;
    message?: string;
  };
};

export class ApiError extends Error {
  status: number;
  code: string;

  constructor(message: string, status: number, code = "unknown_error") {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
  }
}

export async function parseApiError(response: Response): Promise<ApiError> {
  let body: ApiErrorBody | null = null;
  try {
    body = (await response.json()) as ApiErrorBody;
  } catch {
    // Non-JSON response; fall back to a generic message below.
  }

  if (response.status === 429) {
    return new ApiError(
      body?.error?.message ?? "Too many attempts. Please try again shortly.",
      response.status,
      body?.error?.code ?? "rate_limited",
    );
  }

  return new ApiError(
    body?.error?.message ??
      (response.status >= 500
        ? "The server is unavailable right now. Please try again."
        : "Something went wrong. Please try again."),
    response.status,
    body?.error?.code ?? "unknown_error",
  );
}

export async function login(input: {
  email: string;
  password: string;
  remember: boolean;
}): Promise<User> {
  const response = await fetch("/api/auth/login", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    credentials: "include",
    body: JSON.stringify(input),
  });

  if (!response.ok) {
    throw await parseApiError(response);
  }

  const data = (await response.json()) as { user: User };
  return data.user;
}

export async function logout(): Promise<void> {
  const response = await fetch("/api/auth/logout", {
    method: "POST",
    credentials: "include",
  });

  if (!response.ok && response.status !== 204) {
    throw await parseApiError(response);
  }
}
