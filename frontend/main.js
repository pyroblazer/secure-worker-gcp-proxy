const worker = new Worker('worker.js');

document.getElementById('translate').onclick = () => {
  const text = document.getElementById('input').value;
  worker.postMessage(text);
};

worker.onmessage = (e) => {
  document.getElementById('result').textContent = e.data;
};
