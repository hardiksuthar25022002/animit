export type RoleRef = {
  id: string;
  name: string;
  slug: string;
  isSystem: boolean;
};

export type User = {
  id: string;
  email: string;
  name: string;
  role: RoleRef;
  permissions: string[];
  directPermissions: string[];
  isActive: boolean;
  mustChangePassword: boolean;
  createdAt: string;
  updatedAt: string;
};

export type Role = {
  id: string;
  name: string;
  slug: string;
  description: string;
  isSystem: boolean;
  permissions: string[];
  userCount: number;
  createdAt: string;
  updatedAt: string;
};

export type Permission = {
  code: string;
  description: string;
};

export type CreateUserInput = {
  name: string;
  email: string;
  password: string;
  roleId: string;
  isActive: boolean;
  mustChangePassword?: boolean;
  directPermissions?: string[];
};

export type UpdateUserInput = {
  name?: string;
  email?: string;
  password?: string;
  roleId?: string;
  isActive?: boolean;
  mustChangePassword?: boolean;
  directPermissions?: string[];
};

export type RoleInput = {
  name: string;
  description: string;
  permissions: string[];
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

async function apiRequest<T>(path: string, init: RequestInit = {}): Promise<T> {
  const headers = new Headers(init.headers);
  if (init.body) {
    headers.set("Content-Type", "application/json");
  }

  const response = await fetch(path, {
    ...init,
    headers,
    credentials: "include",
  });

  if (!response.ok) {
    throw await parseApiError(response);
  }
  if (response.status === 204) {
    return undefined as T;
  }
  return (await response.json()) as T;
}

export async function login(input: {
  email: string;
  password: string;
  remember: boolean;
}): Promise<User> {
  const data = await apiRequest<{ user: User }>("/api/auth/login", {
    method: "POST",
    body: JSON.stringify(input),
  });
  return data.user;
}

export async function logout(): Promise<void> {
  await apiRequest<void>("/api/auth/logout", { method: "POST" });
}

export async function forgotPassword(email: string): Promise<string> {
  const data = await apiRequest<{ message: string }>("/api/auth/forgot-password", {
    method: "POST",
    body: JSON.stringify({ email }),
  });
  return data.message;
}

export async function resetPassword(input: {
  email: string;
  otp: string;
  newPassword: string;
}): Promise<void> {
  await apiRequest<void>("/api/auth/reset-password", {
    method: "POST",
    body: JSON.stringify(input),
  });
}

export async function changePassword(input: {
  currentPassword: string;
  newPassword: string;
}): Promise<User> {
  const data = await apiRequest<{ user: User }>("/api/auth/change-password", {
    method: "POST",
    body: JSON.stringify(input),
  });
  return data.user;
}

export async function listUsers(): Promise<User[]> {
  const data = await apiRequest<{ users: User[] }>("/api/users");
  return data.users;
}

export async function createUser(input: CreateUserInput): Promise<User> {
  const data = await apiRequest<{ user: User }>("/api/users", {
    method: "POST",
    body: JSON.stringify(input),
  });
  return data.user;
}

export async function updateUser(id: string, input: UpdateUserInput): Promise<User> {
  const data = await apiRequest<{ user: User }>(`/api/users/${id}`, {
    method: "PATCH",
    body: JSON.stringify(input),
  });
  return data.user;
}

export async function deleteUser(id: string): Promise<void> {
  await apiRequest<void>(`/api/users/${id}`, { method: "DELETE" });
}

export async function listRoles(): Promise<Role[]> {
  const data = await apiRequest<{ roles: Role[] }>("/api/roles");
  return data.roles;
}

export async function createRole(input: RoleInput): Promise<Role> {
  const data = await apiRequest<{ role: Role }>("/api/roles", {
    method: "POST",
    body: JSON.stringify(input),
  });
  return data.role;
}

export async function updateRole(id: string, input: RoleInput): Promise<Role> {
  const data = await apiRequest<{ role: Role }>(`/api/roles/${id}`, {
    method: "PATCH",
    body: JSON.stringify(input),
  });
  return data.role;
}

export async function deleteRole(id: string): Promise<void> {
  await apiRequest<void>(`/api/roles/${id}`, { method: "DELETE" });
}

export async function listPermissions(): Promise<Permission[]> {
  const data = await apiRequest<{ permissions: Permission[] }>("/api/permissions");
  return data.permissions;
}
