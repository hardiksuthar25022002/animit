import { Sparkles } from "lucide-react";
import { cn } from "@/lib/utils";

export function BrandMark({
  className,
  showName = true,
}: {
  className?: string;
  showName?: boolean;
}) {
  return (
    <span className={cn("inline-flex items-center gap-2.5", className)}>
      <span className="flex size-9 items-center justify-center rounded-xl bg-primary text-primary-foreground shadow-sm">
        <Sparkles className="size-4.5" aria-hidden="true" />
      </span>
      {showName ? (
        <span className="text-lg font-semibold tracking-tight">Animit</span>
      ) : null}
    </span>
  );
}
