export type SortDirection = "asc" | "desc";

export type SortState<K extends string> = {
  key: K;
  direction: SortDirection;
} | null;

export type SortAccessors<T, K extends string> = Record<
  K,
  (row: T) => string | number | boolean | null | undefined
>;

export const PAGE_SIZE_OPTIONS = [10, 25, 50] as const;
export const DEFAULT_PAGE_SIZE = PAGE_SIZE_OPTIONS[0];

export function nextSort<K extends string>(
  current: SortState<K>,
  key: K,
  initialDirection: SortDirection = "asc",
): SortState<K> {
  if (current?.key !== key) {
    return { key, direction: initialDirection };
  }
  return {
    key,
    direction: current.direction === "asc" ? "desc" : "asc",
  };
}

export function sortRows<T, K extends string>(
  rows: T[],
  sort: SortState<K>,
  accessors: SortAccessors<T, K>,
): T[] {
  if (!sort) return rows;
  const getValue = accessors[sort.key];
  if (!getValue) return rows;
  const direction = sort.direction === "asc" ? 1 : -1;

  return [...rows].sort((left, right) => {
    const a = getValue(left);
    const b = getValue(right);
    if (a == null && b == null) return 0;
    if (a == null) return 1;
    if (b == null) return -1;
    if (typeof a === "number" && typeof b === "number") {
      return (a - b) * direction;
    }
    if (typeof a === "boolean" && typeof b === "boolean") {
      return (Number(a) - Number(b)) * direction;
    }
    return (
      String(a).localeCompare(String(b), undefined, {
        numeric: true,
        sensitivity: "base",
      }) * direction
    );
  });
}

export type PaginationResult<T> = {
  items: T[];
  page: number;
  pageSize: number;
  totalItems: number;
  totalPages: number;
  startIndex: number;
  endIndex: number;
};

export function paginateRows<T>(
  rows: T[],
  page: number,
  pageSize: number,
): PaginationResult<T> {
  const safePageSize = Math.max(1, pageSize);
  const totalPages = Math.max(1, Math.ceil(rows.length / safePageSize));
  const pageClamped = Math.min(Math.max(1, page), totalPages);
  const start = (pageClamped - 1) * safePageSize;
  const items = rows.slice(start, start + safePageSize);
  return {
    items,
    page: pageClamped,
    pageSize: safePageSize,
    totalItems: rows.length,
    totalPages,
    startIndex: rows.length === 0 ? 0 : start + 1,
    endIndex: Math.min(start + safePageSize, rows.length),
  };
}

export function formatTableDate(value: string) {
  return new Intl.DateTimeFormat("en-US", {
    dateStyle: "medium",
    timeZone: "UTC",
  }).format(new Date(value));
}

export function timestampOf(value: string) {
  const parsed = new Date(value).getTime();
  return Number.isNaN(parsed) ? 0 : parsed;
}
