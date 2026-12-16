type StatusBadgeProps = {
  status: "connected" | "disconnected";
  label: string;
};

export function StatusBadge({ status, label }: StatusBadgeProps) {
  const baseClasses =
      "inline-flex items-center rounded-full px-3 py-1 text-sm font-medium";

  const statusClasses =
    status === "connected"
      ? "bg-green-100 text-green-800"
      : "bg-red-100 text-red-800";

  return (
    <span className={`${baseClasses} ${statusClasses}`}>
      {label}
    </span>
  );
}
