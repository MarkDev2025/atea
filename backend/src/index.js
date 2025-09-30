const express = require('express');
const cors = require('cors');
const fs = require('fs');
const path = require('path');
const yaml = require('yaml');
const swaggerUi = require('swagger-ui-express');

const app = express();
const PORT = process.env.PORT || 3000;

app.use(cors());
app.use(express.json());

const swaggerPath = path.join(__dirname, '..', 'swagger.yaml');
const swaggerFile = fs.readFileSync(swaggerPath, 'utf8');
const swaggerDocument = yaml.parse(swaggerFile);

app.get('/health', (req, res) => {
  res.json({ status: 'ok' });
});

app.use('/api-docs', swaggerUi.serve, swaggerUi.setup(swaggerDocument));

app.listen(PORT, () => {
  console.log(`@ea backend listening on port ${PORT}`);
});
