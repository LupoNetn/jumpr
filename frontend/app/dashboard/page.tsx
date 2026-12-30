import type { Metadata } from "next";
import { DashboardShell } from "@/components/dashboard/dashboard-shell";

export const metadata: Metadata = {
  title: "Dashboard",
  description: "Connect GitHub and manage your Jumpr projects.",
};

export default function DashboardPage() {
  return <DashboardShell />;
}
