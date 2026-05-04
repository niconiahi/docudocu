<script>
	let count = $state(0);

	function increment() {
		count++;
	}
</script>

<h1>Svelte 5 Playground</h1>

<p>Count: {count}</p>

<button onclick={increment}>
	Increment
</button>

<style>
	h1 {
		color: #ff3e00;
	}

	button {
		padding: 0.5rem 1rem;
		font-size: 1rem;
		cursor: pointer;
	}
</style>
