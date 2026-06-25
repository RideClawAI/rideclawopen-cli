#!/usr/bin/env node

const fs = require('fs');
const https = require('https');
const path = require('path');

const SWAGGER_URL = process.env.RIDECLAW_SWAGGER_URL || 'https://api.longxiachuxing.com/public/swagger-public.json';

const COMMANDS = [
  {
    key: 'post /open/v1/flight/search',
    command: 'flight search',
    summary: 'Search flights',
    example: 'rideclaw flight search --trip-mode domestic --trip-type oneway --from PEK --to SHA --date 2026-07-01',
    flags: [
      ['--trip-mode', 'Trip mode: domestic|international'],
      ['--trip-type', 'Trip type: oneway|roundtrip'],
      ['--from', 'Departure city or airport code'],
      ['--to', 'Arrival city or airport code'],
      ['--from-airport', 'Optional departure airport code'],
      ['--to-airport', 'Optional arrival airport code'],
      ['--date', 'Departure date, YYYY-MM-DD'],
      ['--return-date', 'Return date for round trips, YYYY-MM-DD'],
      ['--cabin-class', 'Cabin class, defaults to economy'],
      ['--airline', 'Optional airline code'],
      ['--flight-no', 'Optional flight number'],
      ['--depart-time-from', 'Earliest departure time, HH:mm'],
      ['--depart-time-to', 'Latest departure time, HH:mm'],
      ['--adult', 'Adult passenger count'],
      ['--child', 'Child passenger count'],
      ['--infant', 'Infant passenger count'],
      ['--page', 'Page number'],
      ['--page-size', 'Page size'],
      ['--sort-by', 'Sort by: price|time|duration'],
      ['--tag', 'Round-trip return matching tag']
    ]
  },
  {
    key: 'post /open/v1/hotel/search',
    command: 'hotel search',
    summary: 'Search hotels',
    example: 'rideclaw hotel search --city 深圳 --destination 东方科技大厦 --checkin 2026-06-24 --checkout 2026-06-25',
    flags: [
      ['--destination', 'Destination text: city, district, business zone, or hotel name'],
      ['--checkin', 'Check-in date, YYYY-MM-DD'],
      ['--checkout', 'Check-out date, YYYY-MM-DD'],
      ['--city', 'Alias for --adcode; city name or city code'],
      ['--adcode', 'Administrative district code or city name'],
      ['--longitude', 'Longitude for distance sorting'],
      ['--latitude', 'Latitude for distance sorting'],
      ['--room-count', 'Room count'],
      ['--adult-count', 'Adult guest count'],
      ['--scene', 'Scene: couple|family|senior|business|inbound'],
      ['--sort-by', 'Sort by: best|price|rating|star|distance'],
      ['--page', 'Page number'],
      ['--page-size', 'Page size'],
      ['--min-price', 'Minimum price in CNY'],
      ['--max-price', 'Maximum price in CNY'],
      ['--star-levels', 'Star levels, for example 4,5'],
      ['--min-review-score', 'Minimum review score'],
      ['--hotel-brand', 'Hotel brand'],
      ['--max-distance-km', 'Maximum distance in kilometers'],
      ['--has-wifi', 'Filter hotels with WiFi'],
      ['--has-parking', 'Filter hotels with parking'],
      ['--has-swimming-pool', 'Filter hotels with swimming pool'],
      ['--has-gymnasium', 'Filter hotels with gymnasium'],
      ['--has-restaurant', 'Filter hotels with restaurant'],
      ['--has-child-facility', 'Filter hotels with child facilities'],
      ['--keyword', 'Deprecated alias for --destination']
    ]
  },
  {
    key: 'post /open/v1/bus/search',
    command: 'bus search',
    summary: 'Search bus routes',
    example: 'rideclaw bus search --start-city-code 440300 --end-city-code 440100 --date 2026-07-01',
    flags: [
      ['--start-city-code', 'Departure city code'],
      ['--end-city-code', 'Arrival city code'],
      ['--from', 'Alias for --start-city-code'],
      ['--to', 'Alias for --end-city-code'],
      ['--date', 'Departure date, YYYY-MM-DD'],
      ['--start-addr', 'Departure address'],
      ['--start-lng', 'Departure longitude'],
      ['--start-lat', 'Departure latitude'],
      ['--end-addr', 'Arrival address'],
      ['--end-lng', 'Arrival longitude'],
      ['--end-lat', 'Arrival latitude'],
      ['--dist-type', 'Distance filter: 1=0-3km, 2=3-10km'],
      ['--sort-by', 'Sort by: dep_time|price|distance'],
      ['--page', 'Page number'],
      ['--page-size', 'Page size']
    ]
  },
  {
    key: 'get /open/v1/order/{order_id}',
    command: 'order get',
    summary: 'Get order details',
    example: 'rideclaw order get --id ORDER_ID',
    flags: [
      ['--id', 'Order ID']
    ]
  },
  {
    key: 'post /open/v1/order/{order_id}/cancel',
    command: 'order cancel',
    summary: 'Cancel an order',
    example: 'rideclaw order cancel --id ORDER_ID --reason "Changed plan"',
    flags: [
      ['--id', 'Order ID'],
      ['--reason', 'Cancellation reason']
    ]
  }
];

function fetchJSON(url) {
  return new Promise((resolve, reject) => {
    https.get(url, (res) => {
      if (res.statusCode < 200 || res.statusCode >= 300) {
        res.resume();
        reject(new Error(`HTTP ${res.statusCode}`));
        return;
      }
      let data = '';
      res.setEncoding('utf8');
      res.on('data', (chunk) => {
        data += chunk;
      });
      res.on('end', () => {
        try {
          resolve(JSON.parse(data));
        } catch (err) {
          reject(err);
        }
      });
    }).on('error', reject);
  });
}

function swaggerSummary(swagger, command) {
  if (!swagger || !swagger.paths) return command.summary;
  const [method, apiPath] = command.key.split(' ');
  const operation = swagger.paths[apiPath]?.[method];
  return operation?.summary || operation?.description || command.summary;
}

async function main() {
  let swagger = null;
  try {
    swagger = await fetchJSON(SWAGGER_URL);
    console.log(`Fetched Swagger from ${SWAGGER_URL}`);
  } catch (err) {
    console.warn(`Swagger fetch skipped: ${err.message}`);
  }

  let md = '# RideClaw CLI User Guide\n\n';
  md += '> This file is generated by `npm run generate-docs`.\n\n';
  md += '## Install\n\n';
  md += '### Linux / macOS\n\n';
  md += '```bash\n';
  md += 'curl -L https://github.com/RideClawAI/rideclawopen-cli/releases/latest/download/rideclaw-$(uname -s | tr "[:upper:]" "[:lower:]")-amd64 -o rideclaw\n';
  md += 'chmod +x rideclaw\n';
  md += 'sudo mv rideclaw /usr/local/bin/\n';
  md += '```\n\n';
  md += '### Windows\n\n';
  md += 'Download `rideclaw-windows-amd64.exe` from the latest GitHub release.\n\n';
  md += '## Login\n\n';
  md += 'Create an access token in the RideClaw Open Platform console, then run:\n\n';
  md += '```bash\n';
  md += 'rideclaw login --token rdak_test_xxxxx\n';
  md += '```\n\n';
  md += 'The CLI stores config at `~/.rideclaw/config.yaml`. `RIDECLAW_BASE_URL` and `RIDECLAW_TOKEN` override file config.\n\n';
  md += '## Output Formats\n\n';
  md += 'Use `-o table`, `-o json`, or `-o yaml` on API commands.\n\n';
  md += '## Command Reference\n\n';

  for (const command of COMMANDS) {
    md += `### \`rideclaw ${command.command}\`\n\n`;
    md += `${swaggerSummary(swagger, command)}\n\n`;
    md += '**Example:**\n\n';
    md += '```bash\n';
    md += `${command.example}\n`;
    md += '```\n\n';
    md += '**Flags:**\n\n';
    for (const [flag, description] of command.flags) {
      md += `- \`${flag}\`: ${description}\n`;
    }
    md += '\n';
  }

  const docsDir = path.join(__dirname, '..', 'docs');
  fs.mkdirSync(docsDir, { recursive: true });
  fs.writeFileSync(path.join(docsDir, 'USER_GUIDE.md'), md, 'utf8');
  fs.writeFileSync(path.join(docsDir, 'API_REFERENCE.md'), [
    '# API Reference',
    '',
    'The canonical API reference is published at:',
    '',
    '- https://api.longxiachuxing.com/swagger',
    '',
    'Regenerate CLI docs with:',
    '',
    '```bash',
    'make docs',
    '```',
    ''
  ].join('\n'), 'utf8');

  console.log('Generated docs/USER_GUIDE.md');
}

main().catch((err) => {
  console.error(`Generate docs failed: ${err.message}`);
  process.exit(1);
});
