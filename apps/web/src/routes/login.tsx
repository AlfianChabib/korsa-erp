import { createFileRoute, Link } from "@tanstack/react-router";
import { ArrowLeft } from "lucide-react";
import { LoginForm } from "#/features/auth/components/login-form";

export const Route = createFileRoute("/login")({
	head: () => ({
		meta: [
			{
				title: "Masuk — Korsa ERP",
			},
			{
				name: "description",
				content: "Halaman login untuk mengakses sistem operasional Korsa ERP.",
			},
		],
	}),
	component: LoginPage,
});

function LoginPage() {
	return (
		<main className="flex min-h-screen flex-col items-center justify-center px-4 py-10">
			<div className="mb-6 w-full max-w-md">
				<Link
					to="/"
					className="inline-flex items-center gap-1.5 text-sm font-medium text-sea-ink-soft no-underline hover:text-sea-ink"
				>
					<ArrowLeft className="size-4" aria-hidden="true" />
					Kembali ke beranda
				</Link>
			</div>
			<LoginForm />
		</main>
	);
}
