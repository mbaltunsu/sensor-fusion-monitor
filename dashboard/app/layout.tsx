import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "Sensor Fusion Command",
  description:
    "Defense-grade real-time multi-sensor monitoring system. Live GPS, Radar, Drone, Network and Thermal sensor fusion on a 3D operational map.",
  keywords: [
    "sensor fusion",
    "real-time monitoring",
    "defense dashboard",
    "radar tracking",
    "situational awareness",
  ],
  robots: { index: false, follow: false },
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="en" className="h-full">
      <body className="h-full overflow-hidden font-mono antialiased bg-[#0A0A0F] text-[#E0E0E0]">
        {children}
      </body>
    </html>
  );
}
