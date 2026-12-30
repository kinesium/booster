import Speech
import AVFoundation
@main struct M { static func main() async {
  for path in CommandLine.arguments.dropFirst() {
    do {
      let t = SpeechTranscriber(locale: Locale(identifier: "en_US"), transcriptionOptions: [], reportingOptions: [], attributeOptions: [.audioTimeRange])
      let a = SpeechAnalyzer(modules: [t])
      let f = try AVAudioFile(forReading: URL(fileURLWithPath: path))
      async let words: [[Any]] = {
        var out: [[Any]] = []
        for try await r in t.results { for run in r.text.runs { if let k = run.audioTimeRange { let w = String(r.text[run.range].characters).trimmingCharacters(in: .whitespaces); if !w.isEmpty { out.append([w, Int(k.start.seconds * 1000), Int(k.end.seconds * 1000)]) } } } }
        return out
      }()
      if let last = try await a.analyzeSequence(from: f) { try await a.finalizeAndFinish(through: last) } else { await a.cancelAndFinishNow() }
      let w = try await words
      print(String(data: try JSONSerialization.data(withJSONObject: ["file": (path as NSString).lastPathComponent, "words": w]), encoding: .utf8)!)
    } catch { print("{\"file\":\"\(path)\",\"error\":\"\(error)\"}") }
  }
} }
