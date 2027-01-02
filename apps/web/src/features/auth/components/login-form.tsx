import {
	type LoginResult,
	zLoginInputBodyWritable,
} from "@korsa-erp/api-client";
import { useForm } from "@tanstack/react-form";
import { useMutation } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import {
	ArrowLeft,
	CheckCircle2,
	Eye,
	EyeOff,
	Loader2,
	LogOut,
	ShieldCheck,
} from "lucide-react";
import { useState } from "react";
import {
	ProblemAlert,
	type SerializableProblem,
} from "#/components/feedback/problem-alert";
import { Button } from "#/components/ui/button";
import { Input } from "#/components/ui/input";
import { Label } from "#/components/ui/label";
import { loginFn } from "#/server/auth.functions";

const DEMO_EMAIL = "admin@korsa.local";
const DEMO_PASSWORD = "password123";

function validateEmail(value: string): string | undefined {
	const result = zLoginInputBodyWritable.shape.email.safeParse(value.trim());
	if (!result.success) {
		if (value.trim().length === 0) {
			return "Email wajib diisi.";
		}
		return "Masukkan alamat email yang valid.";
	}
	return undefined;
}

function validatePassword(value: string): string | undefined {
	const result = zLoginInputBodyWritable.shape.password.safeParse(value);
	if (!result.success) {
		if (value.length === 0) {
			return "Kata sandi wajib diisi.";
		}
		return "Kata sandi minimal 8 karakter.";
	}
	return undefined;
}

const ROLE_LABELS: Record<LoginResult["user"]["role"], string> = {
	OWNER_ADMIN: "Owner / Admin",
	PURCHASING: "Purchasing",
	WAREHOUSE: "Warehouse",
	SALES: "Sales",
	FINANCE: "Finance",
};

export function LoginForm() {
	const [showPassword, setShowPassword] = useState(false);
	const [problem, setProblem] = useState<SerializableProblem | null>(null);
	const [session, setSession] = useState<LoginResult | null>(null);

	const loginMutation = useMutation({
		mutationFn: (payload: { email: string; password: string }) =>
			loginFn({ data: payload }),
		onMutate: () => {
			setProblem(null);
		},
		onSuccess: (result) => {
			if (!result.ok) {
				setProblem(result.problem);
				return;
			}
			setSession(result.data);
		},
		onError: () => {
			setProblem({
				status: 500,
				title: "Gagal Menghubungi Server",
				detail: "Terjadi kendala saat mengirim permintaan login. Coba lagi.",
			});
		},
	});

	const form = useForm({
		defaultValues: {
			email: "",
			password: "",
		},
		onSubmit: async ({ value }) => {
			await loginMutation.mutateAsync({
				email: value.email.trim(),
				password: value.password,
			});
		},
	});

	if (session) {
		return (
			<div className="island-shell rise-in flex w-full max-w-md flex-col gap-6 rounded-2xl p-7 sm:p-8">
				<div className="flex flex-col items-center gap-3 text-center">
					<div className="flex size-12 items-center justify-center rounded-full bg-palm/12 text-palm">
						<CheckCircle2 className="size-6" aria-hidden="true" />
					</div>
					<div className="flex flex-col gap-1">
						<h1 className="display-title text-2xl font-semibold tracking-tight text-sea-ink">
							Login Berhasil
						</h1>
						<p className="text-sm text-sea-ink-soft">
							Terautentikasi melalui endpoint demo API Korsa ERP.
						</p>
					</div>
				</div>

				<div className="flex flex-col gap-3 rounded-xl border border-line bg-background/70 p-4 text-sm">
					<div className="flex items-center justify-between gap-2">
						<span className="text-muted-foreground">Nama</span>
						<span className="font-semibold text-sea-ink">
							{session.user.name}
						</span>
					</div>
					<div className="flex items-center justify-between gap-2">
						<span className="text-muted-foreground">Email</span>
						<span className="font-medium text-sea-ink">
							{session.user.email}
						</span>
					</div>
					<div className="flex items-center justify-between gap-2">
						<span className="text-muted-foreground">Peran</span>
						<span className="inline-flex items-center gap-1 rounded-full border border-chip-line bg-chip-bg px-2.5 py-0.5 text-xs font-semibold text-palm">
							<ShieldCheck className="size-3.5" aria-hidden="true" />
							{ROLE_LABELS[session.user.role]}
						</span>
					</div>
					<div className="flex items-center justify-between gap-2 border-t border-line pt-3">
						<span className="text-muted-foreground">Masa berlaku token</span>
						<span className="font-mono text-xs text-sea-ink-soft">
							{session.token_type} · {Math.floor(session.expires_in / 60)} menit
						</span>
					</div>
				</div>

				<div className="flex flex-col gap-2.5 sm:flex-row">
					<Button asChild className="flex-1">
						<Link to="/">
							<ArrowLeft data-icon="inline-start" />
							Kembali ke Beranda
						</Link>
					</Button>
					<Button
						type="button"
						variant="outline"
						className="flex-1"
						onClick={() => {
							setSession(null);
							setProblem(null);
							form.reset();
						}}
					>
						<LogOut data-icon="inline-start" />
						Keluar
					</Button>
				</div>
			</div>
		);
	}

	return (
		<div className="island-shell rise-in flex w-full max-w-md flex-col gap-6 rounded-2xl p-7 sm:p-8">
			<div className="flex flex-col gap-2">
				<span className="island-kicker">Korsa ERP</span>
				<h1 className="display-title text-3xl font-semibold tracking-tight text-sea-ink">
					Masuk ke Akun
				</h1>
				<p className="text-sm leading-relaxed text-sea-ink-soft">
					Masukkan kredensial Anda untuk mengakses sistem operasional ERP.
				</p>
			</div>

			{problem ? <ProblemAlert problem={problem} /> : null}

			<form
				noValidate
				className="flex flex-col gap-5"
				onSubmit={(e) => {
					e.preventDefault();
					e.stopPropagation();
					void form.handleSubmit();
				}}
			>
				<form.Field
					name="email"
					validators={{
						onBlur: ({ value }) => validateEmail(value),
						onSubmit: ({ value }) => validateEmail(value),
					}}
				>
					{(field) => {
						const hasError =
							field.state.meta.isTouched && field.state.meta.errors.length > 0;
						const errorId = `${field.name}-error`;

						return (
							<div className="flex flex-col gap-2">
								<Label htmlFor={field.name} className="text-sea-ink">
									Email
								</Label>
								<Input
									id={field.name}
									name={field.name}
									type="email"
									autoComplete="email"
									placeholder="admin@korsa.local"
									value={field.state.value}
									aria-invalid={hasError}
									aria-describedby={hasError ? errorId : undefined}
									disabled={loginMutation.isPending}
									onBlur={field.handleBlur}
									onChange={(e) => {
										field.handleChange(e.target.value);
										if (problem) setProblem(null);
									}}
									className="h-10 bg-background/80"
								/>
								{hasError ? (
									<p
										id={errorId}
										className="text-xs font-medium text-destructive"
									>
										{field.state.meta.errors[0]}
									</p>
								) : null}
							</div>
						);
					}}
				</form.Field>

				<form.Field
					name="password"
					validators={{
						onBlur: ({ value }) => validatePassword(value),
						onSubmit: ({ value }) => validatePassword(value),
					}}
				>
					{(field) => {
						const hasError =
							field.state.meta.isTouched && field.state.meta.errors.length > 0;
						const errorId = `${field.name}-error`;

						return (
							<div className="flex flex-col gap-2">
								<Label htmlFor={field.name} className="text-sea-ink">
									Kata Sandi
								</Label>
								<div className="relative">
									<Input
										id={field.name}
										name={field.name}
										type={showPassword ? "text" : "password"}
										autoComplete="current-password"
										placeholder="Minimal 8 karakter"
										value={field.state.value}
										aria-invalid={hasError}
										aria-describedby={hasError ? errorId : undefined}
										disabled={loginMutation.isPending}
										onBlur={field.handleBlur}
										onChange={(e) => {
											field.handleChange(e.target.value);
											if (problem) setProblem(null);
										}}
										className="h-10 bg-background/80 pr-10"
									/>
									<button
										type="button"
										onClick={() => setShowPassword((prev) => !prev)}
										aria-label={
											showPassword
												? "Sembunyikan kata sandi"
												: "Tampilkan kata sandi"
										}
										className="absolute inset-y-0 right-0 flex w-10 items-center justify-center rounded-r-md text-muted-foreground hover:text-sea-ink focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
									>
										{showPassword ? (
											<EyeOff className="size-4" aria-hidden="true" />
										) : (
											<Eye className="size-4" aria-hidden="true" />
										)}
									</button>
								</div>
								{hasError ? (
									<p
										id={errorId}
										className="text-xs font-medium text-destructive"
									>
										{field.state.meta.errors[0]}
									</p>
								) : null}
							</div>
						);
					}}
				</form.Field>

				<form.Subscribe
					selector={(state) => ({
						isSubmitting: state.isSubmitting,
					})}
				>
					{({ isSubmitting }) => {
						const busy = isSubmitting || loginMutation.isPending;
						return (
							<Button
								type="submit"
								size="lg"
								disabled={busy}
								className="w-full"
							>
								{busy ? (
									<>
										<Loader2
											className="animate-spin"
											data-icon="inline-start"
											aria-hidden="true"
										/>
										Memproses...
									</>
								) : (
									"Masuk"
								)}
							</Button>
						);
					}}
				</form.Subscribe>
			</form>

			<div className="flex flex-col gap-2 rounded-xl border border-line bg-background/55 p-3.5 text-xs text-sea-ink-soft">
				<div className="flex items-center justify-between gap-2">
					<span className="font-semibold text-sea-ink">
						Akun demo (in-memory)
					</span>
					<button
						type="button"
						className="font-semibold text-lagoon-deep underline-offset-2 hover:underline"
						disabled={loginMutation.isPending}
						onClick={() => {
							form.setFieldValue("email", DEMO_EMAIL);
							form.setFieldValue("password", DEMO_PASSWORD);
							setProblem(null);
						}}
					>
						Isi otomatis
					</button>
				</div>
				<div className="flex flex-col gap-0.5 font-mono text-[11px]">
					<span>Email: {DEMO_EMAIL}</span>
					<span>Password: {DEMO_PASSWORD}</span>
				</div>
			</div>
		</div>
	);
}
