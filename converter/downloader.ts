import axios from 'axios';
import m3u8Parser from 'm3u8-parser';
import ffmpeg from 'fluent-ffmpeg';
import { Command } from 'commander';
import fs from 'fs-extra';
import path from 'path';
import { PassThrough } from 'stream';

const program = new Command();
program
  .name('x-spaces-m3u8-downloader')
  .description('Download X/Twitter Space from direct m3u8 playlist URL to MP3')
  .version('1.0.0')
  .requiredOption('-u, --url <url>', 'Direct m3u8 playlist URL (copy from browser Network tab after playing the recording)')
  .option('-o, --output <file>', 'Output MP3 filename (default: space-audio.mp3)')
  .action(async (options: { url: string; output?: string }) => {
    const playlistUrl = options.url;
    const outputFile = options.output || 'space-audio.mp3';
    const chunksDir = './chunks';
    await fs.ensureDir(chunksDir);

    // Fetch master playlist
    const playlistResponse = await axios.get(playlistUrl);
    const playlistContent = playlistResponse.data;

    // Parse segments
    const parser = new m3u8Parser.Parser();
    parser.push(playlistContent);
    parser.end();
    const manifest = parser.manifest;

    const baseUrl = playlistUrl.substring(0, playlistUrl.lastIndexOf('/') + 1);
    const segments = manifest.segments.map((seg: any) => baseUrl + seg.uri);

    console.log(`Found ${segments.length} segments. Downloading...`);

    // Download all chunks sequentially (or parallelize if you want)
    for (let i = 0; i < segments.length; i++) {
      const segUrl = segments[i];
      const chunkPath = path.join(chunksDir, `chunk_${i.toString().padStart(5, '0')}.aac`);
      if (await fs.pathExists(chunkPath)) continue;

      try {
        const response = await axios.get(segUrl, { responseType: 'arraybuffer' });
        await fs.writeFile(chunkPath, response.data);
        process.stdout.write(`\rDownloaded ${i + 1}/${segments.length}`);
      } catch (err) {
        console.error(`\nFailed on segment ${i}:`, err instanceof Error ? err.message : String(err));
        throw err;
      }
    }
    console.log('\nAll chunks downloaded. Merging to MP3...');

    // Merge with FFmpeg
    const passThrough = new PassThrough();
    for (let i = 0; i < segments.length; i++) {
      const chunkPath = path.join(chunksDir, `chunk_${i.toString().padStart(5, '0')}.aac`);
      passThrough.write(await fs.readFile(chunkPath));
    }
    passThrough.end();

    await new Promise((resolve, reject) => {
      ffmpeg(passThrough)
        .inputFormat('aac')
        .audioCodec('libmp3lame')
        .audioBitrate('128k')
        .toFormat('mp3')
        .on('end', resolve)
        .on('error', reject)
        .save(outputFile);
    });

    await fs.remove(chunksDir);
    console.log(`Done! Saved as ${outputFile}`);
  });

program.parse();