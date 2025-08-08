<script lang="ts">
	import { onMount } from 'svelte';

	let dark = false;
	onMount(() => {
		const saved = localStorage.getItem('bs-theme') ?? 'light';
		dark = saved === 'dark';
		toggleTheme(dark);
	});

	function toggleTheme(v: boolean) {
		document.documentElement.setAttribute('data-bs-theme', v ? 'dark' : 'light');
		localStorage.setItem('bs-theme', v ? 'dark' : 'light');
	}

	const cards = [
		{ id: 2, title: '故郷', author: 'ｄ', excerpt: 'ｄ', date: '2025/07/20 11:13', comments: 0 },
		{ id: 1, title: 'SLAUGHTERHOUSE-FIVE', author: 'sa', excerpt: 'for Mary …', date: '2025/07/20 10:43', comments: 0 }
	];
</script>

<svelte:head>
	<meta charset="UTF-8" />
	<meta name="viewport" content="width=device-width,initial-scale=1" />
	<link rel="preconnect" href="https://fonts.googleapis.com" />
	<link rel="stylesheet"
	      href="https://fonts.googleapis.com/css2?family=Shippori+Mincho&family=Noto+Serif+JP:wght@400;700&display=swap" />
	<link rel="stylesheet"
	      href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.2/dist/css/bootstrap.min.css"
	      crossorigin="anonymous" />
	<link rel="stylesheet"
	      href="https://cdn.jsdelivr.net/npm/bootstrap-icons@1.11.3/font/bootstrap-icons.css" />
	<script src="https://cdn.jsdelivr.net/npm/bootstrap@5.3.2/dist/js/bootstrap.bundle.min.js"
	        defer crossorigin="anonymous"></script>
	<title>Novel site name</title>
</svelte:head>

<!-- ☆ ルート要素はこの 1 枚だけ ☆ -->
<div class="d-flex flex-column min-vh-100 bg-body" style="font-family:'Noto Serif JP',serif">
	<nav class="navbar navbar-expand-lg bg-body-tertiary">
		<div class="container-fluid">
			<a class="navbar-brand" href="/novels">東方夜伽話</a>

			<button class="navbar-toggler" type="button"
			        data-bs-toggle="collapse" data-bs-target="#nav"
			        aria-controls="nav" aria-expanded="false" aria-label="Toggle navigation">
				<span class="navbar-toggler-icon"></span>
			</button>

			<div id="nav" class="collapse navbar-collapse">
				<ul class="navbar-nav ms-auto gap-3 align-items-center">
					<li class="nav-item">
						<a class="nav-link" href="/novels/new">
							<i class="bi bi-journal-plus me-1"></i>新規投稿
						</a>
					</li>

					<li class="nav-item dropdown">
						<a class="nav-link dropdown-toggle" href="#" role="button"
						   data-bs-toggle="dropdown" aria-expanded="false">
							アカウント
						</a>
						<ul class="dropdown-menu">
							<li><a class="dropdown-item" href="/users/sign_in">ログイン</a></li>
							<li><a class="dropdown-item" href="/users/sign_up">新規登録</a></li>
							<li><hr class="dropdown-divider"></li>
							<li><a class="dropdown-item" href="/users/password/new">パスワードをお忘れの方</a></li>
						</ul>
					</li>

					<li class="nav-item">
						<div class="form-check form-switch m-0">
							<input id="darkSwitch" class="form-check-input" type="checkbox"
							       bind:checked={dark} on:change={() => toggleTheme(dark)} />
							<label class="form-check-label" for="darkSwitch">Dark</label>
						</div>
					</li>
				</ul>
			</div>
		</div>
	</nav>

	<main class="flex-fill container py-4">
		<section class="row row-cols-1 row-cols-lg-2 g-4">
			{#each cards as c}
				<div class="col">
					<a class="text-decoration-none text-dark" href={`/novels/${c.id}`}>
						<div class="card h-100 shadow-sm border-0 bg-body">
							<div class="card-body d-flex flex-column p-3">
								<h5 class="card-title fs-6">
									<i class="bi bi-music-note me-1"></i>{c.title}
								</h5>
								<p class="card-subtitle text-muted small mb-2">{c.author}</p>
								<p class="card-text small flex-grow-1 lh-sm">{c.excerpt}</p>
								<div class="d-flex justify-content-between small text-muted mt-3">
									<span>投稿日：{c.date}</span>
									<span>💬 {c.comments}</span>
								</div>
							</div>
						</div>
					</a>
				</div>
			{/each}
		</section>
	</main>
</div>

<style>
	/* ここに追加スタイルをどうぞ */
</style>
