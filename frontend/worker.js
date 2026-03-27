onmessage = async function (e) {
  const text = e.data;
  const res = await fetch(`http://localhost:8080/translate?text=${encodeURIComponent(text)}`);
  const data = await res.json();
  postMessage(data.data.translations[0].translatedText);
};
