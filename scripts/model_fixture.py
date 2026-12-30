"""Loopback-only, deterministic protocol fixture for integration tests. No network forwarding."""
import json
import re
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import sys
import time


def message_text(message):
    content = message["content"]
    if isinstance(content, list):
        return "".join(part["text"] for part in content if part["type"] == "text")
    return content


def completion(body):
    if len(body["messages"]) == 1 and message_text(body["messages"][0]) == "test":
        return "OK"
    system, prompt = [message_text(message) for message in body["messages"]]
    if body.get("model")=="arithmetic" and "本轮原文" in system:
        fact=re.search(r"\[1\] (\d+) 加 1 得 (\d+)。",prompt)
        return fact.group(0).split(" ",1)[-1]+"[1]" if fact else "当前资料依据不足"
    if "本轮原文" in system:
        return "条件概率是已知某个条件成立时事件发生的概率。[1]"
    if "概括学习对话" in system:
        return "条件概率的定义与应用"
    payload = json.loads(prompt)
    if body.get("model")=="arithmetic" and "Slots" in system:
        result={"Questions":[]}
        rows=re.findall(r"\[(\d+)\] (\d+) 加 1 得 (\d+)。",payload["Text"])
        for slot,(source,value,answer) in zip(payload["Slots"],rows):
            n=int(value)
            opts=[answer,value]
            correct=[0]
            prompt=f"{n} + 1 等于几？"
            if slot["Kind"]=="判断":
                prompt=f"{n} + 1 = {answer} 是否正确？"
                opts=["正确","错误"]
            if slot["Kind"]=="多选":
                prompt=f"哪些表达式等于 {n} + 1？"
                opts=[answer,f"1 + {n}",value]
                correct=[0,1]
            quote=f"{n} 加 1 得 {answer}。"
            result["Questions"].append(dict(Kind=slot["Kind"],Concept=slot["Concept"],Prompt=prompt,Options=opts,Correct=correct,Source=int(source),Quote=quote,Explanation=quote))
    elif "中文课程" in system:
        result = {
            "Title": "概率入门", "Goal": "理解概率的基本概念",
            "Chapters": [{
                "Title": "条件概率", "Summary": "概率与联合概率", "Difficulty": "基础",
                "Minutes": 60, "Start": payload["First"], "End": payload["Last"],
                "Concepts": [
                    {"ID":str(i), "Name":name, "Explanation":name+"的含义",
                     "Source":i, "Requires":[str(i-1)] if i>1 else []}
                    for i,name in enumerate(["条件概率","事件","联合概率","独立性"],1)
                ]
            }]}
        if "第二章 独立性" in str(payload["Material"]):
            first = result["Chapters"][0]
            first.update(End=3, Minutes=45)
            result["Chapters"].append({
                "Title": "独立性", "Summary": "事件的独立性", "Difficulty": "基础",
                "Minutes": 15, "Start": 4, "End": 4, "Concepts": [first["Concepts"].pop()]
            })
    elif "Slots" in system:
        result = {"Questions":[]}
        for index, slot in enumerate(payload["Slots"]):
            multiple = slot["Kind"]=="多选"
            prefix = "重测" if payload.get("Avoid") else "首次"
            result["Questions"].append({
                "Kind":slot["Kind"], "Concept":slot["Concept"],
                "Prompt":prefix+str(index+1)+" · 选择关于"+slot["Name"]+"的正确说法",
                "Options":["正确陈述","另一正确陈述","错误陈述"] if multiple else ["正确陈述","错误陈述"],
                "Correct":[0,1] if multiple else [0], "Source":3, "Quote":"条件概率",
                "Explanation":"根据教材所给出的定义可判断。"
            })
        if body.get("model") == "partial":
            for q in result["Questions"][0 if payload.get("Avoid") else 1:]:
                q["Quote"] = "不存在的原文"
        if body.get("model") == "fallback":
            for q in result["Questions"]:
                if q["Kind"] == "多选" or not payload.get("Feedback"):
                    q["Quote"] = "不存在的原文"
    elif "Invalid" in system:
        result = {"Invalid":[]}
    else:
        result = {"Valid":False,"Reason":"测试用例指定需要重算"}
    return json.dumps(result, ensure_ascii=False)


class Fixture(BaseHTTPRequestHandler):
    def do_POST(self):
        data = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        denied = {"Bearer incorrect": 401, "Bearer forbidden": 403, "Bearer rate-limit": 429}
        auth = self.headers.get("Authorization", "")
        if auth in denied:
            self.send_response(denied[auth])
            self.send_header("Content-Type", "application/json")
            self.end_headers()
            self.wfile.write(json.dumps({"error": {"message": "private-fixture " + auth}}).encode())
            return
        if data.get("model") in ("deepseek-flash", "deepseek-v4-pro"):
            if (self.path != "/v1/chat/completions" or auth != "Bearer sample-key"
                    or data.get("max_tokens") != 1 or data.get("thinking") != {"type": "disabled"}
                    or data.get("messages") != [{"role": "user", "content": "test"}]):
                self.send_error(400)
                return
        stream = data.get("stream",False)
        if self.path.endswith("/embeddings"):
            result = {"data":[{"index":i,"embedding":[.1,.2,.3,.4]} for i in range(len(data["input"]))]}
        elif data.get("model") == "pricing-fixture":
            result = {"id":"pricing-1","choices":[{"index":0,"message":{"role":"assistant","content":"ok"},"finish_reason":"stop"}],
                      "usage":{"prompt_tokens":1000,"completion_tokens":500,"total_tokens":1500,
                               "prompt_cache_hit_tokens":800,"prompt_cache_miss_tokens":200}}
        elif self.path.endswith("/rerank"):
            result = {"results":[{"index":i,"relevance_score":1/(i+1)} for i in range(len(data["documents"]))]}
        else:
            if data.get("model")=="slow-fixture" and "中文课程" in message_text(data["messages"][0]):
                time.sleep(2)
            if data.get("model")=="slow-paper" and "Slots" in message_text(data["messages"][0]):
                time.sleep(3)
            content=completion(data)
            result={"id":"chat-1","choices":[{"index":0,"message":{"role":"assistant","content":content},"finish_reason":"stop"}],"usage":{"prompt_tokens":5,"completion_tokens":10,"total_tokens":15}}
        self.send_response(200)
        self.send_header("Content-Type","text/event-stream" if stream else "application/json")
        self.end_headers()
        if stream:
            for word in [content[:6],content[6:],""]:
                self.wfile.write(("data: "+json.dumps({"id":"c","choices":[{"index":0,"delta":{"content":word},"finish_reason":None if word else "stop"}]})+"\n\n").encode())
            self.wfile.write(b"data: [DONE]\n\n")
        else:
            self.wfile.write(json.dumps(result).encode())


if __name__=="__main__":
    ThreadingHTTPServer.request_queue_size=64
    ThreadingHTTPServer(("127.0.0.1",int(sys.argv[1]) if len(sys.argv)>1 else 18096),Fixture).serve_forever()

