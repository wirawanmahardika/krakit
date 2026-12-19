export default function LearningLoading() {
  return (
    <div className="container mx-auto px-4 lg:px-8 py-8 space-y-6">
      <div className="skeleton h-32 w-full rounded-box" />
      <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
        <div className="skeleton h-64 rounded-box" />
        <div className="skeleton h-64 md:col-span-2 rounded-box" />
      </div>
    </div>
  );
}
