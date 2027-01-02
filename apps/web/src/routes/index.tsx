import { createFileRoute, Link } from "@tanstack/react-router";
import { Button } from "#/components/ui/button";

export const Route = createFileRoute("/")({ component: Home });

function Home() {
	return (
		<div className="starter-home flex flex-col items-start gap-4 p-8">
			<h1 className="text-4xl font-bold">Welcome to TanStack Start</h1>
			<p className="text-lg">
				Edit <code>src/routes/index.tsx</code> to get started.
			</p>
			<Button asChild>
				<Link to="/login">Masuk ke Korsa ERP</Link>
			</Button>
		</div>
	);
}
