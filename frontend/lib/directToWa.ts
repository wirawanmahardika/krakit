export default function directToWA(pesan: string) {
  const noWa = (process.env.NEXT_PUBLIC_WA || "").replace(/\D/g, "");
  if (!noWa) return;
  const anchorTag = document.createElement("a");
  anchorTag.href = `https://wa.me/${noWa}?text=${encodeURIComponent(pesan)}`;
  anchorTag.target = "_blank";
  anchorTag.rel = "noopener noreferrer";
  anchorTag.click();
}
