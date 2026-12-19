export default function AdminPanelLoading() {
  return (
    <div className="space-y-6">
      <div className="skeleton h-10 w-48" />
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
        {Array.from({ length: 4 }).map((_, i) => (
          <div key={i} className="skeleton h-28 rounded-box" />
        ))}
      </div>
      <div className="skeleton h-64 w-full rounded-box" />
    </div>
  );
}
