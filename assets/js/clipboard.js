function logout() {
	document.cookie = "t=; expires=Thu, 01 Jan 1970 00:00:00 UTC; path=/;";
	window.location.reload();
}

function toggleRain(e) {
	const noise = document.getElementById("noise");
	if(noise.paused) {
		noise.play();
		document.getElementById("noise-btn").style.backgroundColor="var(--color-gray-300)";
		document.getElementById("noise-img-btn").style.filter="invert(0)";
	} else {
		noise.pause();
		document.getElementById("noise-btn").style.backgroundColor="initial";
		document.getElementById("noise-img-btn").style.filter="invert(1)";
	}
}

function copyToClipboard(e) {
	navigator.clipboard.writeText(e.dataset.value);
}

async function decToBase(e, base) {
	const v = await navigator.clipboard.readText();
	const r = Number(v).toString(base).toUpperCase(); // base 8 or 16
	navigator.clipboard.writeText(r);
}

