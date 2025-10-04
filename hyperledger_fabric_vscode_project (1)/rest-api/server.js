
const express = require('express');
const bodyParser = require('body-parser');
const app = express();
const PORT = 3000;

app.use(bodyParser.json());

app.post('/assets', (req, res) => {
    res.send({message: "Create Asset endpoint called", data: req.body});
});

app.get('/assets/:id', (req, res) => {
    res.send({message: `Read Asset endpoint called for ${req.params.id}`});
});

app.listen(PORT, () => console.log(`REST API running on port ${PORT}`));
