import OpenAI from 'openai';

// Connect to BettaGate Gateway endpoint
const client = new OpenAI({
  baseURL: process.env.BG_GATEWAY_URL || 'http://localhost:8080/v1',
  apiKey: process.env.BG_API_KEY || 'bg-sk-your-app-api-key',
});

async function main() {
  console.log('=== BettaGate Node.js Non-Streaming Completion ===');
  const completion = await client.chat.completions.create({
    model: 'gpt-4o',
    messages: [{ role: 'user', content: 'Say hello from TypeScript via BettaGate!' }],
  });
  console.log('Response:', completion.choices[0].message.content);

  console.log('\n=== BettaGate Node.js Streaming Completion ===');
  const stream = await client.chat.completions.create({
    model: 'qwen-max',
    messages: [{ role: 'user', content: 'Count from 1 to 5 with a short description for each number.' }],
    stream: true,
  });

  for await (const chunk of stream) {
    const content = chunk.choices[0]?.delta?.content || '';
    process.stdout.write(content);
  }
  console.log('\n');
}

main().catch(console.error);
