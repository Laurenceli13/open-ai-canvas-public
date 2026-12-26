import { useEffect, useRef, useState } from "react";
import { Button } from "antd";
import { Pause, Volume2 } from "lucide-react";

export function AudioVoiceSampleButton({ url, label }: { url: string; label: string }) {
    const audioRef = useRef<HTMLAudioElement | null>(null);
    const [playing, setPlaying] = useState(false);

    useEffect(() => {
        audioRef.current?.pause();
        audioRef.current = null;
        setPlaying(false);
        return () => audioRef.current?.pause();
    }, [url]);

    const toggle = async () => {
        if (playing) {
            audioRef.current?.pause();
            setPlaying(false);
            return;
        }
        const audio = audioRef.current || new Audio(url);
        audioRef.current = audio;
        audio.onended = () => setPlaying(false);
        try {
            await audio.play();
            setPlaying(true);
        } catch {
            setPlaying(false);
        }
    };

    return (
        <Button size="small" icon={playing ? <Pause className="size-3.5" /> : <Volume2 className="size-3.5" />} aria-label={`${playing ? "停止" : "试听"} ${label}`} onClick={() => void toggle()}>
            {playing ? "停止" : "试听"}
        </Button>
    );
}
