import { AlertCircle } from "lucide-react";
import { cn } from "#/lib/utils";

export interface SerializableProblemError {
	location?: string;
	message: string;
}

export interface SerializableProblem {
	type?: string;
	title?: string;
	status?: number;
	detail?: string;
	instance?: string;
	errors?: SerializableProblemError[];
}

interface ProblemAlertProps {
	problem: SerializableProblem;
	className?: string;
}

export function ProblemAlert({ problem, className }: ProblemAlertProps) {
	const title = problem.title ?? "Terjadi kesalahan";
	const detail = problem.detail;
	const fieldErrors = problem.errors?.filter((item) => item.message) ?? [];

	return (
		<div
			role="alert"
			className={cn(
				"flex gap-3 rounded-lg border border-destructive/30 bg-destructive/8 p-3.5 text-sm text-destructive",
				className,
			)}
		>
			<AlertCircle className="mt-0.5 size-4 shrink-0" aria-hidden="true" />
			<div className="flex flex-col gap-1">
				<p className="font-semibold leading-snug">
					{title}
					{typeof problem.status === "number" ? (
						<span className="ml-1.5 font-normal opacity-80">
							({problem.status})
						</span>
					) : null}
				</p>
				{detail ? <p className="leading-relaxed opacity-90">{detail}</p> : null}
				{fieldErrors.length > 0 ? (
					<ul className="mt-1 list-disc pl-4 leading-relaxed opacity-90">
						{fieldErrors.map((err) => (
							<li key={`${err.location ?? "field"}:${err.message}`}>
								{err.location ? (
									<span className="font-medium">{err.location}: </span>
								) : null}
								{err.message}
							</li>
						))}
					</ul>
				) : null}
			</div>
		</div>
	);
}
