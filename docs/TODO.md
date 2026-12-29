# TODO

后续需要实现的需求都记在这里。

## 限流：按天限额与积分档位

现状：`apiRateLimits`（`client.go`）只能表达"每分钟请求数"，每个接口一个数值，并且取文档里最低积分档位的限额。TuShare 有两类限流要求现在表达不了。

### 1. 按天限额

接口限制的是每天的请求次数，不是每分钟。

| 接口 | 文档 | 按天限额 |
| --- | --- | --- |
| `report_rc` | [doc_id=292](https://tushare.pro/document/2?doc_id=292) | 2000 积分试用每天 10 次；8000 积分每天 100000 次；10000 积分以上不限总量 |
| `cyq_perf` | [doc_id=293](https://tushare.pro/document/2?doc_id=293) | 5000 积分每天 20000 次；10000 积分每天 200000 次；15000 积分不限总量 |
| `cyq_chips` | [doc_id=294](https://tushare.pro/document/2?doc_id=294) | 5000 积分每天 20000 次，且每分钟 200 次；10000 积分每天 200000 次；15000 积分不限总量 |
| `limit_list_d` | [doc_id=298](https://tushare.pro/document/2?doc_id=298) | 5000 积分每天 10000 次；8000 积分以上不限总量 |
| `kpl_list` | [doc_id=347](https://tushare.pro/document/2?doc_id=347) | 5000 积分每天 10000 次；8000 积分以上不限总量 |
| `idx_anns` | [doc_id=460](https://tushare.pro/document/2?doc_id=460) | 每天 1000 次，且每分钟 50 次 |

### 2. 区分积分档位

同一个接口在不同积分档位下限额不同，需要按用户的积分选择限额。

| 接口 | 文档 | 分档限额 |
| --- | --- | --- |
| `daily` | [doc_id=27](https://tushare.pro/document/2?doc_id=27) | 120 积分每分钟 50 次；5000 积分每分钟 500 次 |
| `report_rc`、`cyq_perf`、`cyq_chips` | 见上表 | 按天限额同样按档位区分 |
| `limit_list_d` | [doc_id=298](https://tushare.pro/document/2?doc_id=298) | 5000 积分每分钟 200 次；8000 积分以上每分钟 500 次 |
| `kpl_list` | [doc_id=347](https://tushare.pro/document/2?doc_id=347) | 5000 积分每分钟 200 次；8000 积分以上每分钟 500 次 |
| `etf_basic` | [doc_id=385](https://tushare.pro/document/2?doc_id=385) | 5000 积分未给出每分钟限额；8000 积分每分钟 500 次 |
| `fund_factor_pro` | [doc_id=359](https://tushare.pro/document/2?doc_id=359) | 5000 积分每分钟 30 次；8000 积分以上每分钟 500 次 |
| `idx_factor_pro` | [doc_id=358](https://tushare.pro/document/2?doc_id=358) | 5000 积分每分钟 30 次；8000 积分以上每分钟 500 次 |
| `fund_portfolio` | [doc_id=121](https://tushare.pro/document/2?doc_id=121) | 5000 积分每分钟 200 次；8000 积分以上每分钟 500 次 |
| `shibor_lpr` | [doc_id=151](https://tushare.pro/document/2?doc_id=151) | 120 积分未给出每分钟限额，按 50 次配置；5000 积分每分钟 500 次 |

### 需要的能力（方案待定）

- `RateLimitConfig` 增加按天限额字段，限流器按天计数。
- 客户端配置增加积分档位，`resolveRateLimit` 按档位选择限额。
- `apiRateLimits` 从"接口 → 单个限额"改成"接口 → 各档位限额"。

### 实现之前的处理方式

- 文档给了每分钟限额的接口，照常配进 `apiRateLimits`，取最低档位的数值（`daily` 50 次、`cyq_chips` 200 次、`stk_holdernumber` 200 次）。
- 只有按天限额、或高档位没给数值的接口，不配 `apiRateLimits`，限额要求写在方法注释里。
- 基础档没给每分钟限额、按经验值配置的接口（`shibor_lpr` 按 50 次），在 `apiRateLimits` 的注释里写明是假设值。
