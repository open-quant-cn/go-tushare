# 接口清单

[返回首页](../README.md) · [使用指南](usage.md) · [English](api_en.md)

[股票](#股票) · [ETF](#etf) · [指数](#指数) · [公募基金](#公募基金) · [债券](#债券) · [外汇](#外汇) · [港股](#港股) · [美股](#美股) · [宏观经济](#宏观经济) · [大模型语料](#大模型语料) · [期货](#期货) · [现货](#现货) · [期权](#期权) · [量化因子](#量化因子)

按 [TuShare 数据分类](https://tushare.pro/document/2)整理，共 277 个接口。点击数据名称查看官方参数和权限，点击 Go 方法查看参数类型、返回字段和实现。

例如，搜索 `daily_basic` 或「每日指标」，就能找到 `Stock.DailyFundamentals`。调用时在方法前加上客户端变量名，如 `api.Stock.DailyFundamentals`。

- ✅ 表示 SDK 已实现。账号能否调用取决于 TuShare 授权。
- 积分列显示最低门槛。标有「试用」的接口在该档位有使用限制，频率、条数和正式权限以官方文档为准。
- 标有「单独授权」的接口没有积分门槛，需在[权限中心](https://tushare.pro/weborder/#/permission)单独开通，权限项目见各接口文档。
- 277 个接口均已实现。查不到想要的数据时，请查看[未列入的接口](#未列入的接口)。

## [股票](https://tushare.pro/document/2?doc_id=14)

### 基础数据

| 数据接口 | TuShare API | Go 方法 | 最低积分 | 状态 |
| --- | --- | --- | ---: | :---: |
| [上市公司基本信息](https://tushare.pro/document/2?doc_id=112) | `stock_company` | [`Stock.Company`](../tushare/stock_company.go) | 120 | ✅ |
| [IPO新股上市](https://tushare.pro/document/2?doc_id=123) | `new_share` | [`Stock.NewShare`](../tushare/stock_new_share.go) | 120 | ✅ |
| [股票列表](https://tushare.pro/document/2?doc_id=25) | `stock_basic` | [`Stock.StockBasic`](../tushare/stock_basic.go) | 2000 | ✅ |
| [交易日历](https://tushare.pro/document/2?doc_id=26) | `trade_cal` | [`Stock.TradeCalender`](../tushare/stock_trade_cal.go) | 2000 | ✅ |
| [上市公司管理层](https://tushare.pro/document/2?doc_id=193) | `stk_managers` | [`Stock.Managers`](../tushare/stock_managers.go) | 2000 | ✅ |
| [管理层薪酬和持股](https://tushare.pro/document/2?doc_id=194) | `stk_rewards` | [`Stock.Rewards`](../tushare/stock_rewards.go) | 2000 | ✅ |
| [北交所新旧代码对照](https://tushare.pro/document/2?doc_id=375) | `bse_mapping` | [`Stock.BSEMapping`](../tushare/stock_bse_mapping.go) | 2000 | ✅ |
| [ST股票列表](https://tushare.pro/document/2?doc_id=397) | `stock_st` | [`Stock.ST`](../tushare/stock_st.go) | 3000 | ✅ |
| [沪深港通股票列表](https://tushare.pro/document/2?doc_id=398) | `stock_hsgt` | [`Stock.HSGT`](../tushare/stock_hsgt.go) | 3000 | ✅ |
| [股票历史列表](https://tushare.pro/document/2?doc_id=262) | `bak_basic` | [`Stock.History`](../tushare/stock_history.go) | 5000 | ✅ |
| [ST风险警示板股票](https://tushare.pro/document/2?doc_id=423) | `st` | [`Stock.STRisk`](../tushare/stock_st_risk.go) | 6000 | ✅ |
| [每日股本（盘前）](https://tushare.pro/document/2?doc_id=329) | `stk_premarket` | [`Stock.DailyPremarketShareCapital`](../tushare/stock_daily_premarket_share_capital.go) | 单独授权 | ✅ |

### 行情数据

| 数据接口 | TuShare API | Go 方法 | 最低积分 | 状态 |
| --- | --- | --- | ---: | :---: |
| [历史日线](https://tushare.pro/document/2?doc_id=27) | `daily` | [`Stock.DailyBar`](../tushare/stock_daily_bar.go) | 120（试用） | ✅ |
| [周线行情](https://tushare.pro/document/2?doc_id=144) | `weekly` | [`Stock.WeeklyBar`](../tushare/stock_weekly_bar.go) | 2000 | ✅ |
| [月线行情](https://tushare.pro/document/2?doc_id=145) | `monthly` | [`Stock.MonthlyBar`](../tushare/stock_monthly_bar.go) | 2000 | ✅ |
| [周/月线行情(每日更新)](https://tushare.pro/document/2?doc_id=336) | `stk_weekly_monthly` | [`Stock.PeriodicBarSnapshot`](../tushare/stock_periodic_bar_snapshot.go) | 2000 | ✅ |
| [周/月线复权行情(每日更新)](https://tushare.pro/document/2?doc_id=365) | `stk_week_month_adj` | [`Stock.PeriodicBarAdjuestedSnapshot`](../tushare/stock_periodic_bar_adjuested_snapshot.go) | 2000 | ✅ |
| [复权因子](https://tushare.pro/document/2?doc_id=28) | `adj_factor` | [`Stock.AdjustmentFactor`](../tushare/stock_adj_factor.go) | 2000 | ✅ |
| [每日指标](https://tushare.pro/document/2?doc_id=32) | `daily_basic` | [`Stock.DailyFundamentals`](../tushare/stock_daily_fundamentals.go) | 2000 | ✅ |
| [每日涨跌停价格](https://tushare.pro/document/2?doc_id=183) | `stk_limit` | [`Stock.DailyPriceLimit`](../tushare/stock_daily_price_limit.go) | 2000 | ✅ |
| [每日停复牌信息](https://tushare.pro/document/2?doc_id=214) | `suspend_d` | [`Stock.TradingSuspension`](../tushare/stock_trading_suspension.go) | 2000 | ✅ |
| [备用行情](https://tushare.pro/document/2?doc_id=255) | `bak_daily` | [`Stock.DailyBarExtended`](../tushare/stock_daily_bar_extended.go) | 5000 | ✅ |
| [实时日线](https://tushare.pro/document/2?doc_id=372) | `rt_k` | [`Stock.RealtimeDailyBar`](../tushare/stock_realtime_daily_bar.go) | 单独授权 | ✅ |
| [历史分钟](https://tushare.pro/document/2?doc_id=370) | `stk_mins` | [`Stock.MinuteBar`](../tushare/stock_minute_bar.go) | 单独授权 | ✅ |
| [实时分钟](https://tushare.pro/document/2?doc_id=374) | `rt_min` | [`Stock.RealtimeMinuteBar`](../tushare/stock_realtime_minute_bar.go) | 单独授权 | ✅ |
| [A股实时分钟-日累计](https://tushare.pro/document/2?doc_id=457) | `rt_min_daily` | [`Stock.RealtimeMinuteBarDaily`](../tushare/stock_realtime_minute_bar_daily.go) | 单独授权 | ✅ |

### 财务数据

| 数据接口 | TuShare API | Go 方法 | 最低积分 | 状态 |
| --- | --- | --- | ---: | :---: |
| [利润表](https://tushare.pro/document/2?doc_id=33) | `income` | [`Stock.IncomeStatement`](../tushare/stock_income_statement.go) | 2000 | ✅ |
| [资产负债表](https://tushare.pro/document/2?doc_id=36) | `balancesheet` | [`Stock.BalanceSheet`](../tushare/stock_balance_sheet.go) | 2000 | ✅ |
| [现金流量表](https://tushare.pro/document/2?doc_id=44) | `cashflow` | [`Stock.CashFlowStatement`](../tushare/stock_cash_flow_statement.go) | 2000 | ✅ |
| [业绩预告](https://tushare.pro/document/2?doc_id=45) | `forecast` | [`Stock.EarningsForecast`](../tushare/stock_earnings_forecast.go) | 2000 | ✅ |
| [业绩快报](https://tushare.pro/document/2?doc_id=46) | `express` | [`Stock.EarningsExpress`](../tushare/stock_earnings_express.go) | 2000 | ✅ |
| [分红送股数据](https://tushare.pro/document/2?doc_id=103) | `dividend` | [`Stock.Dividend`](../tushare/stock_dividend.go) | 2000 | ✅ |
| [财务指标数据](https://tushare.pro/document/2?doc_id=79) | `fina_indicator` | [`Stock.FinancialIndicators`](../tushare/stock_financial_indicators.go) | 2000 | ✅ |
| [财务审计意见](https://tushare.pro/document/2?doc_id=80) | `fina_audit` | [`Stock.FinancialAudit`](../tushare/stock_financial_audit.go) | 2000 | ✅ |
| [主营业务构成](https://tushare.pro/document/2?doc_id=81) | `fina_mainbz` | [`Stock.FinancialMainBusiness`](../tushare/stock_financial_main_business.go) | 2000 | ✅ |
| [财报披露日期表](https://tushare.pro/document/2?doc_id=162) | `disclosure_date` | [`Stock.FinancialDisclosureSchedule`](../tushare/stock_financial_disclosure_schedule.go) | 2000 | ✅ |

### 参考数据

| 数据接口 | TuShare API | Go 方法 | 最低积分 | 状态 |
| --- | --- | --- | ---: | :---: |
| [前十大股东](https://tushare.pro/document/2?doc_id=61) | `top10_holders` | [`Stock.Top10Shareholder`](../tushare/stock_top10_shareholder.go) | 2000 | ✅ |
| [前十大流通股东](https://tushare.pro/document/2?doc_id=62) | `top10_floatholders` | [`Stock.Top10FloatShareholder`](../tushare/stock_top10_float_shareholder.go) | 2000 | ✅ |
| [股权质押统计数据](https://tushare.pro/document/2?doc_id=110) | `pledge_stat` | [`Stock.SharePledgeStatistics`](../tushare/stock_share_pledge_statistics.go) | 2000 | ✅ |
| [股权质押明细数据](https://tushare.pro/document/2?doc_id=111) | `pledge_detail` | [`Stock.SharePledgeDetail`](../tushare/stock_share_pledge_detail.go) | 2000 | ✅ |
| [股票回购](https://tushare.pro/document/2?doc_id=124) | `repurchase` | [`Stock.ShareRepurchase`](../tushare/stock_share_repurchase.go) | 2000 | ✅ |
| [大宗交易](https://tushare.pro/document/2?doc_id=161) | `block_trade` | [`Stock.BlockTrade`](../tushare/stock_block_trade.go) | 2000 | ✅ |
| [股东人数](https://tushare.pro/document/2?doc_id=166) | `stk_holdernumber` | [`Stock.ShareholderCount`](../tushare/stock_shareholder_count.go) | 2000 | ✅ |
| [股东增减持](https://tushare.pro/document/2?doc_id=175) | `stk_holdertrade` | [`Stock.ShareholdingChange`](../tushare/stock_shareholding_change.go) | 2000 | ✅ |
| [股票增发](https://tushare.pro/document/2?doc_id=494) | `stk_seasoned` | [`Stock.ShareIssuance`](../tushare/stock_share_issuance.go) | 2000 | ✅ |
| [限售股解禁](https://tushare.pro/document/2?doc_id=160) | `share_float` | [`Stock.ShareUnlock`](../tushare/stock_share_unlock.go) | 5000 | ✅ |
| [个股异常波动](https://tushare.pro/document/2?doc_id=451) | `stk_shock` | [`Stock.StockAbnormalMovement`](../tushare/stock_abnormal_movement.go) | 6000 | ✅ |
| [个股严重异常波动](https://tushare.pro/document/2?doc_id=452) | `stk_high_shock` | [`Stock.StockSevereAbnormalMovement`](../tushare/stock_severe_abnormal_movement.go) | 6000 | ✅ |
| [交易所重点提示证券](https://tushare.pro/document/2?doc_id=453) | `stk_alert` | [`Stock.ExchangeWatchlist`](../tushare/stock_exchange_watchlist.go) | 6000 | ✅ |
| [境外投资者持股信息](https://tushare.pro/document/2?doc_id=559) | `fgn_hold` | [`Stock.ForeignInvestorHolding`](../tushare/stock_foreign_investor_holding.go) | 6000 | ✅ |
| [上市公司要约收购](https://tushare.pro/document/2?doc_id=560) | `tender_offer` | [`Stock.TenderOffer`](../tushare/stock_tender_offer.go) | 6000 | ✅ |

### 特色数据

| 数据接口 | TuShare API | Go 方法 | 最低积分 | 状态 |
| --- | --- | --- | ---: | :---: |
| [券商盈利预测数据](https://tushare.pro/document/2?doc_id=292) | `report_rc` | [`Stock.AnalystEarningsForecast`](../tushare/stock_analyst_earnings_forecast.go) | 2000（试用） | ✅ |
| [每日筹码及胜率](https://tushare.pro/document/2?doc_id=293) | `cyq_perf` | [`Stock.DailyChipStatistics`](../tushare/stock_daily_chip_statistics.go) | 5000 | ✅ |
| [每日筹码分布](https://tushare.pro/document/2?doc_id=294) | `cyq_chips` | [`Stock.DailyChipDistribution`](../tushare/stock_daily_chip_distribution.go) | 5000 | ✅ |
| [AH股比价](https://tushare.pro/document/2?doc_id=399) | `stk_ah_comparison` | [`Stock.AHSharePriceRatio`](../tushare/stock_ah_share_price_ratio.go) | 5000 | ✅ |
| [机构调研数据](https://tushare.pro/document/2?doc_id=275) | `stk_surv` | [`Stock.InstitutionalResearchRecord`](../tushare/stock_institutional_research_record.go) | 5000 | ✅ |
| [神奇九转指标](https://tushare.pro/document/2?doc_id=364) | `stk_nineturn` | [`Stock.TDSequential`](../tushare/stock_td_sequential.go) | 6000 | ✅ |
| [券商月度金股](https://tushare.pro/document/2?doc_id=267) | `broker_recommend` | [`Stock.MonthlyBrokerRecommendation`](../tushare/stock_monthly_broker_recommendation.go) | 6000 | ✅ |
| [股票开盘集合竞价数据](https://tushare.pro/document/2?doc_id=353) | `stk_auction_o` | [`Stock.OpeningAuction`](../tushare/stock_opening_auction.go) | 单独授权 | ✅ |
| [股票收盘集合竞价数据](https://tushare.pro/document/2?doc_id=354) | `stk_auction_c` | [`Stock.ClosingAuction`](../tushare/stock_closing_auction.go) | 单独授权 | ✅ |

### 两融及转融通

| 数据接口 | TuShare API | Go 方法 | 最低积分 | 状态 |
| --- | --- | --- | ---: | :---: |
| [融资融券交易汇总](https://tushare.pro/document/2?doc_id=58) | `margin` | [`Stock.DailyMarginTradingSummary`](../tushare/stock_daily_margin_trading_summary.go) | 2000 | ✅ |
| [融资融券交易明细](https://tushare.pro/document/2?doc_id=59) | `margin_detail` | [`Stock.DailyMarginTradingDetail`](../tushare/stock_daily_margin_trading_detail.go) | 2000 | ✅ |
| [融资融券标的（盘前）](https://tushare.pro/document/2?doc_id=326) | `margin_secs` | [`Stock.DailyMarginEligibleSecurity`](../tushare/stock_daily_margin_eligible_security.go) | 2000 | ✅ |
| [转融资交易汇总](https://tushare.pro/document/2?doc_id=331) | `slb_len` | [`Stock.DailyMarginRefinancingSummary`](../tushare/stock_daily_margin_refinancing_summary.go) | 2000 | ✅ |
| [融资融券市场每日统计](https://tushare.pro/document/2?doc_id=539) | `margin_mkt_d` | [`Stock.DailyMarginMarketStatistics`](../tushare/stock_daily_margin_market_statistics.go) | 6000 | ✅ |
| [融资融券市场月度统计](https://tushare.pro/document/2?doc_id=540) | `margin_mkt_m` | [`Stock.MonthlyMarginMarketStatistics`](../tushare/stock_monthly_margin_market_statistics.go) | 6000 | ✅ |
| [融资融券担保券统计](https://tushare.pro/document/2?doc_id=541) | `margin_coll` | [`Stock.DailyMarginCollateralStatistics`](../tushare/stock_daily_margin_collateral_statistics.go) | 6000 | ✅ |

### 资金流向数据

| 数据接口 | TuShare API | Go 方法 | 最低积分 | 状态 |
| --- | --- | --- | ---: | :---: |
| [大盘资金流向（DC）](https://tushare.pro/document/2?doc_id=345) | `moneyflow_mkt_dc` | [`Stock.DailyMarketMoneyFlowDC`](../tushare/stock_daily_market_money_flow_dc.go) | 120（试用） | ✅ |
| [个股资金流向](https://tushare.pro/document/2?doc_id=170) | `moneyflow` | [`Stock.DailyStockMoneyFlow`](../tushare/stock_daily_stock_money_flow.go) | 2000 | ✅ |
| [个股资金流向（DC）](https://tushare.pro/document/2?doc_id=349) | `moneyflow_dc` | [`Stock.DailyStockMoneyFlowDC`](../tushare/stock_daily_stock_money_flow_dc.go) | 5000 | ✅ |
| [个股资金流向（THS）](https://tushare.pro/document/2?doc_id=348) | `moneyflow_ths` | [`Stock.DailyStockMoneyFlowTHS`](../tushare/stock_daily_stock_money_flow_ths.go) | 6000 | ✅ |
| [板块资金流向（THS）](https://tushare.pro/document/2?doc_id=371) | `moneyflow_cnt_ths` | [`Stock.DailyConceptMoneyFlowTHS`](../tushare/stock_daily_concept_money_flow_ths.go) | 6000 | ✅ |
| [行业资金流向（THS）](https://tushare.pro/document/2?doc_id=343) | `moneyflow_ind_ths` | [`Stock.DailyIndustryMoneyFlowTHS`](../tushare/stock_daily_industry_money_flow_ths.go) | 6000 | ✅ |
| [板块资金流向（DC）](https://tushare.pro/document/2?doc_id=344) | `moneyflow_ind_dc` | [`Stock.DailySectorMoneyFlowDC`](../tushare/stock_daily_sector_money_flow_dc.go) | 6000 | ✅ |

### 打板专题数据

| 数据接口 | TuShare API | Go 方法 | 最低积分 | 状态 |
| --- | --- | --- | ---: | :---: |
| [龙虎榜每日统计单](https://tushare.pro/document/2?doc_id=106) | `top_list` | [`Stock.TopList`](../tushare/stock_top_list.go) | 2000 | ✅ |
| [龙虎榜机构交易单](https://tushare.pro/document/2?doc_id=107) | `top_inst` | [`Stock.TopListInstitution`](../tushare/stock_top_list_institution.go) | 5000 | ✅ |
| [涨跌停和炸板数据](https://tushare.pro/document/2?doc_id=298) | `limit_list_d` | [`Stock.DailyPriceLimitList`](../tushare/stock_daily_price_limit_list.go) | 5000 | ✅ |
| [市场游资最全名录](https://tushare.pro/document/2?doc_id=311) | `hm_list` | [`Stock.HotMoneyList`](../tushare/stock_hot_money_list.go) | 5000 | ✅ |
| [榜单数据（KP）](https://tushare.pro/document/2?doc_id=347) | `kpl_list` | [`Stock.DailyPriceLimitListKPL`](../tushare/stock_daily_price_limit_list_kpl.go) | 5000 | ✅ |
| [题材成分（KP）](https://tushare.pro/document/2?doc_id=351) | `kpl_concept_cons` | [`Stock.ConceptMemberKPL`](../tushare/stock_concept_member_kpl.go) | 5000 | ✅ |
| [TS概念板块分类](https://tushare.pro/document/2?doc_id=555) | `ts_index` | [`Stock.SectorIndexTS`](../tushare/stock_sector_index_ts.go) | 6000 | ✅ |
| [TS概念板块成分](https://tushare.pro/document/2?doc_id=557) | `ts_member` | [`Stock.SectorMemberTS`](../tushare/stock_sector_member_ts.go) | 6000 | ✅ |
| [TS概念板块行情](https://tushare.pro/document/2?doc_id=556) | `ts_daily` | [`Stock.SectorDailyBarTS`](../tushare/stock_sector_daily_bar_ts.go) | 6000 | ✅ |
| [THS概念板块分类](https://tushare.pro/document/2?doc_id=259) | `ths_index` | [`Stock.SectorIndexTHS`](../tushare/stock_sector_index_ths.go) | 6000 | ✅ |
| [THS概念板块行情](https://tushare.pro/document/2?doc_id=260) | `ths_daily` | [`Stock.SectorDailyBarTHS`](../tushare/stock_sector_daily_bar_ths.go) | 6000 | ✅ |
| [THS概念板块成分](https://tushare.pro/document/2?doc_id=261) | `ths_member` | [`Stock.SectorMemberTHS`](../tushare/stock_sector_member_ths.go) | 6000 | ✅ |
| [DC概念板块分类](https://tushare.pro/document/2?doc_id=362) | `dc_index` | [`Stock.SectorIndexDC`](../tushare/stock_sector_index_dc.go) | 6000 | ✅ |
| [DC概念板块成分](https://tushare.pro/document/2?doc_id=363) | `dc_member` | [`Stock.SectorMemberDC`](../tushare/stock_sector_member_dc.go) | 6000 | ✅ |
| [DC概念板块行情](https://tushare.pro/document/2?doc_id=382) | `dc_daily` | [`Stock.SectorDailyBarDC`](../tushare/stock_sector_daily_bar_dc.go) | 6000 | ✅ |
| [THS热榜](https://tushare.pro/document/2?doc_id=320) | `ths_hot` | [`Stock.HotListTHS`](../tushare/stock_hot_list_ths.go) | 6000 | ✅ |
| [TDX概念板块分类](https://tushare.pro/document/2?doc_id=376) | `tdx_index` | [`Stock.SectorIndexTDX`](../tushare/stock_sector_index_tdx.go) | 6000 | ✅ |
| [TDX概念板块成分](https://tushare.pro/document/2?doc_id=377) | `tdx_member` | [`Stock.SectorMemberTDX`](../tushare/stock_sector_member_tdx.go) | 6000 | ✅ |
| [TDX概念板块行情](https://tushare.pro/document/2?doc_id=378) | `tdx_daily` | [`Stock.SectorDailyBarTDX`](../tushare/stock_sector_daily_bar_tdx.go) | 6000 | ✅ |
| [概念成分（KP）](https://tushare.pro/document/2?doc_id=561) | `kpl_member` | [`Stock.SectorMemberKPL`](../tushare/stock_sector_member_kpl.go) | 6000 | ✅ |
| [THS涨跌停榜单](https://tushare.pro/document/2?doc_id=355) | `limit_list_ths` | [`Stock.DailyPriceLimitListTHS`](../tushare/stock_daily_price_limit_list_ths.go) | 8000 | ✅ |
| [涨停股票连板天梯](https://tushare.pro/document/2?doc_id=356) | `limit_step` | [`Stock.DailyPriceLimitUpLadder`](../tushare/stock_daily_price_limit_up_ladder.go) | 8000 | ✅ |
| [涨停最强板块统计](https://tushare.pro/document/2?doc_id=357) | `limit_cpt_list` | [`Stock.DailyPriceLimitUpSectorList`](../tushare/stock_daily_price_limit_up_sector_list.go) | 8000 | ✅ |
| [DC热榜](https://tushare.pro/document/2?doc_id=321) | `dc_hot` | [`Stock.HotListDC`](../tushare/stock_hot_list_dc.go) | 8000 | ✅ |
| [游资交易每日明细](https://tushare.pro/document/2?doc_id=312) | `hm_detail` | [`Stock.HotMoneyDetail`](../tushare/stock_hot_money_detail.go) | 10000 | ✅ |
| [开盘竞价成交（当日）](https://tushare.pro/document/2?doc_id=369) | `stk_auction` | [`Stock.DailyOpeningAuction`](../tushare/stock_daily_opening_auction.go) | 单独授权 | ✅ |

## [ETF](https://tushare.pro/document/2?doc_id=384)

| 数据接口 | TuShare API | Go 方法 | 最低积分 | 状态 |
| --- | --- | --- | ---: | :---: |
| [ETF复权因子](https://tushare.pro/document/2?doc_id=199) | `fund_adj` | [`Fund.ETFAdjustmentFactor`](../tushare/fund_etf_adjustment_factor.go) | 2000 | ✅ |
| [ETF每日涨跌停价格](https://tushare.pro/document/2?doc_id=491) | `etf_limit` | [`Fund.ETFDailyPriceLimit`](../tushare/fund_etf_daily_price_limit.go) | 2000 | ✅ |
| [ETF基本信息](https://tushare.pro/document/2?doc_id=385) | `etf_basic` | [`Fund.ETFBasic`](../tushare/fund_etf_basic.go) | 5000 | ✅ |
| [ETF日线行情](https://tushare.pro/document/2?doc_id=127) | `fund_daily` | [`Fund.ETFDailyBar`](../tushare/fund_etf_daily_bar.go) | 5000 | ✅ |
| [技术面因子(专业版)](https://tushare.pro/document/2?doc_id=359) | `fund_factor_pro` | [`Fund.ProDailyTechFactors`](../tushare/fund_pro_daily_tech_factors.go) | 5000 | ✅ |
| [ETF跟踪指数](https://tushare.pro/document/2?doc_id=386) | `etf_index` | [`Fund.ETFBenchmarkIndex`](../tushare/fund_etf_benchmark_index.go) | 8000 | ✅ |
| [ETF份额规模](https://tushare.pro/document/2?doc_id=408) | `etf_share_size` | [`Fund.ETFDailyShareSize`](../tushare/fund_etf_daily_share_size.go) | 8000 | ✅ |
| [每日篮子组合（沪市 PCF）](https://tushare.pro/document/2?doc_id=471) | `etf_sh_cons` | [`Fund.ETFDailyPCFConstituentSH`](../tushare/fund_etf_daily_pcf_constituent_sh.go) | 8000 | ✅ |
| [每日篮子组合（深市 PCF）](https://tushare.pro/document/2?doc_id=472) | `etf_sz_cons` | [`Fund.ETFDailyPCFConstituentSZ`](../tushare/fund_etf_daily_pcf_constituent_sz.go) | 8000 | ✅ |
| [ETF申赎清单明细(沪市)](https://tushare.pro/document/2?doc_id=535) | `etf_bs_sh_detail` | [`Fund.ETFDailyPCFDetailSH`](../tushare/fund_etf_daily_pcf_detail_sh.go) | 8000 | ✅ |
| [ETF申赎清单明细(深市)](https://tushare.pro/document/2?doc_id=536) | `etf_bs_sz_detail` | [`Fund.ETFDailyPCFDetailSZ`](../tushare/fund_etf_daily_pcf_detail_sz.go) | 8000 | ✅ |
| [ETF实时分钟](https://tushare.pro/document/2?doc_id=416) | `rt_etf_min` | [`Fund.ETFRealtimeMinuteBar`](../tushare/fund_etf_realtime_minute_bar.go) | 单独授权 | ✅ |
| [ETF实时分钟-日累计](https://tushare.pro/document/2?doc_id=470) | `rt_etf_min_daily` | [`Fund.ETFRealtimeMinuteBarDaily`](../tushare/fund_etf_realtime_minute_bar_daily.go) | 单独授权 | ✅ |
| [ETF历史分钟](https://tushare.pro/document/2?doc_id=387) | `etf_mins` | [`Fund.ETFMinuteBar`](../tushare/fund_etf_minute_bar.go) | 单独授权 | ✅ |
| [ETF实时日线](https://tushare.pro/document/2?doc_id=400) | `rt_etf_k` | [`Fund.ETFRealtimeDailyBar`](../tushare/fund_etf_realtime_daily_bar.go) | 单独授权 | ✅ |
| [ETF当日集合竞价](https://tushare.pro/document/2?doc_id=493) | `etf_auction` | [`Fund.ETFDailyAuction`](../tushare/fund_etf_daily_auction.go) | 单独授权 | ✅ |
| [ETF实时参考](https://tushare.pro/document/2?doc_id=454) | `rt_etf_sz_iopv` | [`Fund.ETFRealtimeIOPVSZ`](../tushare/fund_etf_realtime_iopv_sz.go) | 单独授权 | ✅ |

## [指数](https://tushare.pro/document/2?doc_id=93)

| 数据接口 | TuShare API | Go 方法 | 最低积分 | 状态 |
| --- | --- | --- | ---: | :---: |
| [指数周线行情](https://tushare.pro/document/2?doc_id=171) | `index_weekly` | [`Index.WeeklyBar`](../tushare/index_weekly_bar.go) | 600 | ✅ |
| [指数月线行情](https://tushare.pro/document/2?doc_id=172) | `index_monthly` | [`Index.MonthlyBar`](../tushare/index_monthly_bar.go) | 600 | ✅ |
| [沪深市场每日交易统计](https://tushare.pro/document/2?doc_id=215) | `daily_info` | [`Index.MarketDailyTradingSummary`](../tushare/index_market_daily_trading_summary.go) | 600 | ✅ |
| [指数基本信息](https://tushare.pro/document/2?doc_id=94) | `index_basic` | [`Index.Basic`](../tushare/index_basic.go) | 2000 | ✅ |
| [指数日线行情](https://tushare.pro/document/2?doc_id=95) | `index_daily` | [`Index.DailyBar`](../tushare/index_daily_bar.go) | 2000 | ✅ |
| [指数成分和权重](https://tushare.pro/document/2?doc_id=96) | `index_weight` | [`Index.MonthlyWeight`](../tushare/index_monthly_weight.go) | 2000 | ✅ |
| [大盘指数每日指标](https://tushare.pro/document/2?doc_id=128) | `index_dailybasic` | [`Index.DailyFundamentals`](../tushare/index_daily_fundamentals.go) | 2000 | ✅ |
| [申万行业分类](https://tushare.pro/document/2?doc_id=181) | `index_classify` | [`Index.IndustryClassificationSW`](../tushare/index_industry_classification_sw.go) | 2000 | ✅ |
| [申万行业成分（分级）](https://tushare.pro/document/2?doc_id=335) | `index_member_all` | [`Index.IndustryMemberSW`](../tushare/index_industry_member_sw.go) | 2000 | ✅ |
| [深圳市场每日交易情况](https://tushare.pro/document/2?doc_id=268) | `sz_daily_info` | [`Index.MarketDailyTradingSummarySZ`](../tushare/index_market_daily_trading_summary_sz.go) | 2000 | ✅ |
| [申万日线行情](https://tushare.pro/document/2?doc_id=327) | `sw_daily` | [`Index.DailyBarSW`](../tushare/index_daily_bar_sw.go) | 5000 | ✅ |
| [中信行业成分](https://tushare.pro/document/2?doc_id=373) | `ci_index_member` | [`Index.IndustryMemberCI`](../tushare/index_industry_member_ci.go) | 5000 | ✅ |
| [中信行业指数日行情](https://tushare.pro/document/2?doc_id=308) | `ci_daily` | [`Index.DailyBarCI`](../tushare/index_daily_bar_ci.go) | 5000 | ✅ |
| [指数技术面因子(专业版)](https://tushare.pro/document/2?doc_id=358) | `idx_factor_pro` | [`Index.DailyTechnicalFactors`](../tushare/index_daily_technical_factors.go) | 5000 | ✅ |
| [美股恐慌指数行情](https://tushare.pro/document/2?doc_id=498) | `vix_index` | [`Index.VIXDailyBar`](../tushare/index_vix_daily_bar.go) | 5000 | ✅ |
| [国际主要指数](https://tushare.pro/document/2?doc_id=211) | `index_global` | [`Index.GlobalIndexDailyBar`](../tushare/index_global_index_daily_bar.go) | 6000 | ✅ |
| [指数公司公告](https://tushare.pro/document/2?doc_id=460) | `idx_anns` | [`Index.ProviderAnnouncement`](../tushare/index_provider_announcement.go) | 6000 | ✅ |
| [中信指数日度成分权重](https://tushare.pro/document/2?doc_id=518) | `ci_index_weight_d` | [`Index.DailyWeightCI`](../tushare/index_daily_weight_ci.go) | 10000 | ✅ |
| [指数实时日线](https://tushare.pro/document/2?doc_id=403) | `rt_idx_k` | [`Index.RealtimeDailyBar`](../tushare/index_realtime_daily_bar.go) | 单独授权 | ✅ |
| [指数实时分钟](https://tushare.pro/document/2?doc_id=420) | `rt_idx_min` | [`Index.RealtimeMinuteBar`](../tushare/index_realtime_minute_bar.go) | 单独授权 | ✅ |
| [指数历史分钟](https://tushare.pro/document/2?doc_id=419) | `idx_mins` | [`Index.MinuteBar`](../tushare/index_minute_bar.go) | 单独授权 | ✅ |
| [申万实时行情](https://tushare.pro/document/2?doc_id=417) | `rt_sw_k` | [`Index.RealtimeDailyBarSW`](../tushare/index_realtime_daily_bar_sw.go) | 单独授权 | ✅ |
| [SW历史分钟](https://tushare.pro/document/2?doc_id=469) | `sw_mins` | [`Index.MinuteBarSW`](../tushare/index_minute_bar_sw.go) | 单独授权 | ✅ |
| [指数实时分钟-日累计](https://tushare.pro/document/2?doc_id=420) | `rt_idx_min_daily` | [`Index.RealtimeMinuteBarDaily`](../tushare/index_realtime_minute_bar_daily.go) | 单独授权 | ✅ |

## [公募基金](https://tushare.pro/document/2?doc_id=18)

| 数据接口 | TuShare API | Go 方法 | 最低积分 | 状态 |
| --- | --- | --- | ---: | :---: |
| [基金分红](https://tushare.pro/document/2?doc_id=120) | `fund_div` | [`Fund.Dividend`](../tushare/fund_dividend.go) | 400 | ✅ |
| [基金经理](https://tushare.pro/document/2?doc_id=208) | `fund_manager` | [`Fund.Manager`](../tushare/fund_manager.go) | 500 | ✅ |
| [基金管理人](https://tushare.pro/document/2?doc_id=118) | `fund_company` | [`Fund.ManagementCompany`](../tushare/fund_management_company.go) | 1500 | ✅ |
| [基金列表](https://tushare.pro/document/2?doc_id=19) | `fund_basic` | [`Fund.Basic`](../tushare/fund_basic.go) | 2000 | ✅ |
| [基金规模](https://tushare.pro/document/2?doc_id=207) | `fund_share` | [`Fund.DailySharesOutstanding`](../tushare/fund_daily_shares_outstanding.go) | 2000 | ✅ |
| [基金净值](https://tushare.pro/document/2?doc_id=119) | `fund_nav` | [`Fund.DailyNAV`](../tushare/fund_daily_nav.go) | 2000 | ✅ |
| [基金业绩基准](https://tushare.pro/document/2?doc_id=462) | `mkt_idx_bmk` | [`Fund.BenchmarkIndex`](../tushare/fund_benchmark_index.go) | 5000 | ✅ |
| [基金持仓](https://tushare.pro/document/2?doc_id=121) | `fund_portfolio` | [`Fund.Holding`](../tushare/fund_holding.go) | 5000 | ✅ |
| [新发基金申报数据](https://tushare.pro/document/2?doc_id=537) | `csrc_fund_new` | [`Fund.RegistrationApplication`](../tushare/fund_registration_application.go) | 5000 | ✅ |

## [债券](https://tushare.pro/document/2?doc_id=184)

| 数据接口 | TuShare API | Go 方法 | 最低积分 | 状态 |
| --- | --- | --- | ---: | :---: |
| [柜台流通式债券报价](https://tushare.pro/document/2?doc_id=322) | `bc_otcqt` | [`Bond.OTCBondQuote`](../tushare/bond_otc_bond_quote.go) | 500 | ✅ |
| [柜台流通式债券最优报价](https://tushare.pro/document/2?doc_id=323) | `bc_bestotcqt` | [`Bond.OTCBondBestQuote`](../tushare/bond_otc_bond_best_quote.go) | 500 | ✅ |
| [可转债历史日线](https://tushare.pro/document/2?doc_id=187) | `cb_daily` | [`Bond.ConvertibleBondDailyBar`](../tushare/bond_convertible_bond_daily_bar.go) | 2000 | ✅ |
| [可转债基础信息](https://tushare.pro/document/2?doc_id=185) | `cb_basic` | [`Bond.ConvertibleBondBasic`](../tushare/bond_convertible_bond_basic.go) | 2000 | ✅ |
| [可转债发行](https://tushare.pro/document/2?doc_id=186) | `cb_issue` | [`Bond.ConvertibleBondIssuance`](../tushare/bond_convertible_bond_issuance.go) | 2000 | ✅ |
| [可转债转股结果](https://tushare.pro/document/2?doc_id=247) | `cb_share` | [`Bond.ConvertibleBondConversionResult`](../tushare/bond_convertible_bond_conversion_result.go) | 2000 | ✅ |
| [可转债债券评级](https://tushare.pro/document/2?doc_id=458) | `cb_rating` | [`Bond.ConvertibleBondRating`](../tushare/bond_convertible_bond_rating.go) | 2000 | ✅ |
| [债券回购日行情](https://tushare.pro/document/2?doc_id=256) | `repo_daily` | [`Bond.BondRepoDailyBar`](../tushare/bond_repo_daily_bar.go) | 2000 | ✅ |
| [全球财经事件](https://tushare.pro/document/2?doc_id=233) | `eco_cal` | [`Macro.GlobalEconomicEvent`](../tushare/macro_global_economic_event.go) | 2000 | ✅ |
| [可转债赎回信息](https://tushare.pro/document/2?doc_id=269) | `cb_call` | [`Bond.ConvertibleBondRedemption`](../tushare/bond_convertible_bond_redemption.go) | 5000 | ✅ |
| [可转债票面利率](https://tushare.pro/document/2?doc_id=305) | `cb_rate` | [`Bond.ConvertibleBondCouponRate`](../tushare/bond_convertible_bond_coupon_rate.go) | 5000 | ✅ |
| [可转债十大持有人](https://tushare.pro/document/2?doc_id=459) | `top10_cb_holders` | [`Bond.ConvertibleBondTop10Holder`](../tushare/bond_convertible_bond_top10_holder.go) | 5000 | ✅ |
| [大宗交易](https://tushare.pro/document/2?doc_id=271) | `bond_blk` | [`Bond.BondBlockTradeSummary`](../tushare/bond_block_trade_summary.go) | 5000 | ✅ |
| [大宗交易明细](https://tushare.pro/document/2?doc_id=272) | `bond_blk_detail` | [`Bond.BondBlockTradeDetail`](../tushare/bond_block_trade_detail.go) | 5000 | ✅ |
| [可转债技术面因子(专业版)](https://tushare.pro/document/2?doc_id=392) | `cb_factor_pro` | [`Bond.ConvertibleBondDailyTechnicalFactors`](../tushare/bond_convertible_bond_daily_technical_factors.go) | 8000 | ✅ |
| [可转债实时日线](https://tushare.pro/document/2?doc_id=538) | `rt_cb_k` | [`Bond.ConvertibleBondRealtimeDailyBar`](../tushare/bond_convertible_bond_realtime_daily_bar.go) | 单独授权 | ✅ |
| [可转债转股价变动](https://tushare.pro/document/2?doc_id=246) | `cb_price_chg` | [`Bond.ConvertibleBondConversionPriceChange`](../tushare/bond_convertible_bond_conversion_price_change.go) | 单独授权 | ✅ |
| [国债收益率曲线](https://tushare.pro/document/2?doc_id=201) | `yc_cb` | [`Bond.CNTreasuryYieldCurve`](../tushare/bond_cn_treasury_yield_curve.go) | 单独授权 | ✅ |

## [外汇](https://tushare.pro/document/2?doc_id=177)

| 数据接口 | TuShare API | Go 方法 | 最低积分 | 状态 |
| --- | --- | --- | ---: | :---: |
| [人民币汇率中间价](https://tushare.pro/document/2?doc_id=517) | `fx_midrate` | [`Forex.CNYCentralParityRate`](../tushare/forex_cny_central_parity_rate.go) | 2000 | ✅ |
| [外汇基础信息（海外）](https://tushare.pro/document/2?doc_id=178) | `fx_obasic` | [`Forex.FXBasic`](../tushare/forex_fx_basic.go) | 2000 | ✅ |
| [外汇日线行情](https://tushare.pro/document/2?doc_id=179) | `fx_daily` | [`Forex.FXDailyBar`](../tushare/forex_fx_daily_bar.go) | 2000 | ✅ |

### 官方储备资产

| 数据接口 | TuShare API | Go 方法 | 最低积分 | 状态 |
| --- | --- | --- | ---: | :---: |
| [外汇储备](https://tushare.pro/document/2?doc_id=520) | `fx_reserves` | [`Macro.CNFXReserves`](../tushare/macro_cnfx_reserves.go) | 5000 | ✅ |
| [黄金储备](https://tushare.pro/document/2?doc_id=521) | `gold_reserves` | [`Macro.CNGoldReserves`](../tushare/macro_cn_gold_reserves.go) | 5000 | ✅ |
| [特别提款权](https://tushare.pro/document/2?doc_id=522) | `sdr_reserves` | [`Macro.CNSDRReserves`](../tushare/macro_cnsdr_reserves.go) | 5000 | ✅ |

## [港股](https://tushare.pro/document/2?doc_id=190)

| 数据接口 | TuShare API | Go 方法 | 最低积分 | 状态 |
| --- | --- | --- | ---: | :---: |
| [港股基础信息](https://tushare.pro/document/2?doc_id=191) | `hk_basic` | [`Stock.HKStockBasic`](../tushare/stock_hk_stock_basic.go) | 2000 | ✅ |
| [港股交易日历](https://tushare.pro/document/2?doc_id=250) | `hk_tradecal` | [`Stock.HKTradingCalendar`](../tushare/stock_hk_trading_calendar.go) | 2000 | ✅ |
| [港股日线行情](https://tushare.pro/document/2?doc_id=192) | `hk_daily` | [`Stock.HKDailyBar`](../tushare/stock_hk_daily_bar.go) | 单独授权 | ✅ |
| [港股复权行情](https://tushare.pro/document/2?doc_id=339) | `hk_daily_adj` | [`Stock.HKAdjustedDailyBar`](../tushare/stock_hk_adjusted_daily_bar.go) | 单独授权 | ✅ |
| [港股复权因子](https://tushare.pro/document/2?doc_id=401) | `hk_adjfactor` | [`Stock.HKAdjustmentFactor`](../tushare/stock_hk_adjustment_factor.go) | 单独授权 | ✅ |
| [港股分钟行情](https://tushare.pro/document/2?doc_id=304) | `hk_mins` | [`Stock.HKMinuteBar`](../tushare/stock_hk_minute_bar.go) | 单独授权 | ✅ |
| [港股实时日线](https://tushare.pro/document/2?doc_id=383) | `rt_hk_k` | [`Stock.HKRealtimeDailyBar`](../tushare/stock_hk_realtime_daily_bar.go) | 单独授权 | ✅ |
| [港股利润表](https://tushare.pro/document/2?doc_id=389) | `hk_income` | [`Stock.HKIncomeStatement`](../tushare/stock_hk_income_statement.go) | 单独授权 | ✅ |
| [港股资产负债表](https://tushare.pro/document/2?doc_id=390) | `hk_balancesheet` | [`Stock.HKBalanceSheet`](../tushare/stock_hk_balance_sheet.go) | 单独授权 | ✅ |
| [港股现金流量表](https://tushare.pro/document/2?doc_id=391) | `hk_cashflow` | [`Stock.HKCashFlowStatement`](../tushare/stock_hk_cash_flow_statement.go) | 单独授权 | ✅ |
| [港股财务指标数据](https://tushare.pro/document/2?doc_id=388) | `hk_fina_indicator` | [`Stock.HKFinancialIndicators`](../tushare/stock_hk_financial_indicators.go) | 单独授权 | ✅ |

## [美股](https://tushare.pro/document/2?doc_id=251)

| 数据接口 | TuShare API | Go 方法 | 最低积分 | 状态 |
| --- | --- | --- | ---: | :---: |
| [美股基础信息](https://tushare.pro/document/2?doc_id=252) | `us_basic` | [`Stock.USStockBasic`](../tushare/stock_us_stock_basic.go) | 120（试用） | ✅ |
| [美股交易日历](https://tushare.pro/document/2?doc_id=253) | `us_tradecal` | [`Stock.USTradingCalendar`](../tushare/stock_us_trading_calendar.go) | 5000 | ✅ |
| [美股ETF列表](https://tushare.pro/document/2?doc_id=504) | `us_etf_basic` | [`Fund.USETFBasic`](../tushare/fund_us_etf_basic.go) | 5000 | ✅ |
| [美股日线行情](https://tushare.pro/document/2?doc_id=254) | `us_daily` | [`Stock.USDailyBar`](../tushare/stock_us_daily_bar.go) | 单独授权 | ✅ |
| [美股复权行情](https://tushare.pro/document/2?doc_id=338) | `us_daily_adj` | [`Stock.USAdjustedDailyBar`](../tushare/stock_us_adjusted_daily_bar.go) | 单独授权 | ✅ |
| [美股复权因子](https://tushare.pro/document/2?doc_id=402) | `us_adjfactor` | [`Stock.USAdjustmentFactor`](../tushare/stock_us_adjustment_factor.go) | 单独授权 | ✅ |
| [美股ETF日行情表](https://tushare.pro/document/2?doc_id=506) | `us_etf_daily` | [`Fund.USETFDailyBar`](../tushare/fund_us_etf_daily_bar.go) | 单独授权 | ✅ |
| [美股利润表](https://tushare.pro/document/2?doc_id=394) | `us_income` | [`Stock.USIncomeStatement`](../tushare/stock_us_income_statement.go) | 单独授权 | ✅ |
| [美股资产负债表](https://tushare.pro/document/2?doc_id=395) | `us_balancesheet` | [`Stock.USBalanceSheet`](../tushare/stock_us_balance_sheet.go) | 单独授权 | ✅ |
| [美股现金流量表](https://tushare.pro/document/2?doc_id=396) | `us_cashflow` | [`Stock.USCashFlowStatement`](../tushare/stock_us_cash_flow_statement.go) | 单独授权 | ✅ |
| [美股财务指标数据](https://tushare.pro/document/2?doc_id=393) | `us_fina_indicator` | [`Stock.USFinancialIndicators`](../tushare/stock_us_financial_indicators.go) | 单独授权 | ✅ |
| [美国金融期货期权持仓明细](https://tushare.pro/document/2?doc_id=558) | `us_fut_cot_tff` | [`Futures.USFuturesOptionsPositionDetail`](../tushare/futures_us_futures_options_position_detail.go) | 单独授权 | ✅ |

## [宏观经济](https://tushare.pro/document/2?doc_id=147)

### 国内宏观

| 数据接口 | TuShare API | Go 方法 | 最低积分 | 状态 |
| --- | --- | --- | ---: | :---: |
| [中国经济数据发布日程](https://tushare.pro/document/2?doc_id=461) | `cn_schedule` | [`Macro.CNEconomicReleaseSchedule`](../tushare/macro_cn_economic_release_schedule.go) | 2000 | ✅ |

### 国内宏观 / 利率数据

| 数据接口 | TuShare API | Go 方法 | 最低积分 | 状态 |
| --- | --- | --- | ---: | :---: |
| [Shibor利率](https://tushare.pro/document/2?doc_id=149) | `shibor` | [`Macro.SHIBOR`](../tushare/macro_shibor.go) | 120 | ✅ |
| [Shibor报价数据](https://tushare.pro/document/2?doc_id=150) | `shibor_quote` | [`Macro.SHIBORQuote`](../tushare/macro_shibor_quote.go) | 120 | ✅ |
| [LPR贷款基础利率](https://tushare.pro/document/2?doc_id=151) | `shibor_lpr` | [`Macro.CNLPR`](../tushare/macro_cnlpr.go) | 120（试用） | ✅ |
| [Libor利率](https://tushare.pro/document/2?doc_id=152) | `libor` | [`Macro.LIBOR`](../tushare/macro_libor.go) | 120 | ✅ |
| [Hibor利率](https://tushare.pro/document/2?doc_id=153) | `hibor` | [`Macro.HIBOR`](../tushare/macro_hibor.go) | 120 | ✅ |
| [温州民间借贷利率](https://tushare.pro/document/2?doc_id=173) | `wz_index` | [`Macro.WenzhouPrivateLendingRate`](../tushare/macro_wenzhou_private_lending_rate.go) | 2000 | ✅ |
| [广州民间借贷利率](https://tushare.pro/document/2?doc_id=174) | `gz_index` | [`Macro.GuangzhouPrivateLendingRate`](../tushare/macro_guangzhou_private_lending_rate.go) | 2000 | ✅ |

### 国内宏观 / 国民经济

| 数据接口 | TuShare API | Go 方法 | 最低积分 | 状态 |
| --- | --- | --- | ---: | :---: |
| [国内生产总值（GDP）](https://tushare.pro/document/2?doc_id=227) | `cn_gdp` | [`Macro.CNGDP`](../tushare/macro_cngdp.go) | 600 | ✅ |

### 国内宏观 / 价格指数

| 数据接口 | TuShare API | Go 方法 | 最低积分 | 状态 |
| --- | --- | --- | ---: | :---: |
| [居民消费价格指数（CPI）](https://tushare.pro/document/2?doc_id=228) | `cn_cpi` | [`Macro.CNCPI`](../tushare/macro_cncpi.go) | 600 | ✅ |
| [工业生产者出厂价格指数（PPI）](https://tushare.pro/document/2?doc_id=245) | `cn_ppi` | [`Macro.CNPPI`](../tushare/macro_cnppi.go) | 600 | ✅ |

### 国内宏观 / 金融 / 货币供应量

| 数据接口 | TuShare API | Go 方法 | 最低积分 | 状态 |
| --- | --- | --- | ---: | :---: |
| [货币供应量（月）](https://tushare.pro/document/2?doc_id=242) | `cn_m` | [`Macro.CNMonthlyMoneySupply`](../tushare/macro_cn_monthly_money_supply.go) | 600 | ✅ |

### 国内宏观 / 金融 / 社会融资

| 数据接口 | TuShare API | Go 方法 | 最低积分 | 状态 |
| --- | --- | --- | ---: | :---: |
| [社融增量（月度）](https://tushare.pro/document/2?doc_id=310) | `sf_month` | [`Macro.CNMonthlySocialFinancing`](../tushare/macro_cn_monthly_social_financing.go) | 2000 | ✅ |

### 国内宏观 / 景气度

| 数据接口 | TuShare API | Go 方法 | 最低积分 | 状态 |
| --- | --- | --- | ---: | :---: |
| [采购经理指数（PMI）](https://tushare.pro/document/2?doc_id=325) | `cn_pmi` | [`Macro.CNPMI`](../tushare/macro_cnpmi.go) | 5000 | ✅ |

### 国际宏观 / 美国利率

| 数据接口 | TuShare API | Go 方法 | 最低积分 | 状态 |
| --- | --- | --- | ---: | :---: |
| [国债收益率曲线利率](https://tushare.pro/document/2?doc_id=219) | `us_tycr` | [`Macro.USTreasuryYieldCurve`](../tushare/macro_us_treasury_yield_curve.go) | 120 | ✅ |
| [国债实际收益率曲线利率](https://tushare.pro/document/2?doc_id=220) | `us_trycr` | [`Macro.USTreasuryRealYieldCurve`](../tushare/macro_us_treasury_real_yield_curve.go) | 120 | ✅ |
| [短期国债利率](https://tushare.pro/document/2?doc_id=221) | `us_tbr` | [`Macro.USTreasuryBillRate`](../tushare/macro_us_treasury_bill_rate.go) | 120 | ✅ |
| [国债长期利率](https://tushare.pro/document/2?doc_id=222) | `us_tltr` | [`Macro.USTreasuryLongTermRate`](../tushare/macro_us_treasury_long_term_rate.go) | 120 | ✅ |
| [国债长期利率平均值](https://tushare.pro/document/2?doc_id=223) | `us_trltr` | [`Macro.USTreasuryLongTermRealRateAverage`](../tushare/macro_us_treasury_long_term_real_rate_average.go) | 120 | ✅ |

### 国际宏观 / 美国景气度

| 数据接口 | TuShare API | Go 方法 | 最低积分 | 状态 |
| --- | --- | --- | ---: | :---: |
| [采购经理人指数](https://tushare.pro/document/2?doc_id=524) | `us_pmi` | [`Macro.USPMI`](../tushare/macro_uspmi.go) | 5000 | ✅ |

### 国际宏观 / 美国国民经济

| 数据接口 | TuShare API | Go 方法 | 最低积分 | 状态 |
| --- | --- | --- | ---: | :---: |
| [美国劳工统计局BLS](https://tushare.pro/document/2?doc_id=526) | `us_unemployment` | [`Macro.USLaborMarketIndicators`](../tushare/macro_us_labor_market_indicators.go) | 5000 | ✅ |
| [美国零售销售月度变化](https://tushare.pro/document/2?doc_id=527) | `us_rs` | [`Macro.USRetailSalesMoM`](../tushare/macro_us_retail_sales_mo_m.go) | 5000 | ✅ |
| [美国新房开工数量](https://tushare.pro/document/2?doc_id=528) | `us_hs` | [`Macro.USHousingStarts`](../tushare/macro_us_housing_starts.go) | 5000 | ✅ |
| [美国新发建筑许可](https://tushare.pro/document/2?doc_id=531) | `us_bp` | [`Macro.USBuildingPermits`](../tushare/macro_us_building_permits.go) | 5000 | ✅ |
| [美国职位空缺与劳动力流动调查](https://tushare.pro/document/2?doc_id=533) | `us_job_offers` | [`Macro.USJOLTS`](../tushare/macro_usjolts.go) | 5000 | ✅ |

### 国际宏观 / 美国价格指数

| 数据接口 | TuShare API | Go 方法 | 最低积分 | 状态 |
| --- | --- | --- | ---: | :---: |
| [美国生产者价格指数](https://tushare.pro/document/2?doc_id=532) | `us_ppi` | [`Macro.USPPI`](../tushare/macro_usppi.go) | 5000 | ✅ |

### 国际宏观 / 韩国市场

| 数据接口 | TuShare API | Go 方法 | 最低积分 | 状态 |
| --- | --- | --- | ---: | :---: |
| [韩国股票市场趋势](https://tushare.pro/document/2?doc_id=509) | `stk_trend_kofia` | [`Macro.KRStockMarketTrend`](../tushare/macro_kr_stock_market_trend.go) | 5000 | ✅ |
| [韩国股票市场资金详情](https://tushare.pro/document/2?doc_id=510) | `stk_funding_kofia` | [`Macro.KRStockMarketFunding`](../tushare/macro_kr_stock_market_funding.go) | 5000 | ✅ |
| [韩国资产管理公司的AUM](https://tushare.pro/document/2?doc_id=511) | `fund_aum_amc_kofia` | [`Macro.KRFundAUMByCompany`](../tushare/macro_kr_fund_aum_by_company.go) | 5000 | ✅ |
| [韩国投资资产类型的基金AUM](https://tushare.pro/document/2?doc_id=512) | `fund_aum_type_kofia` | [`Macro.KRFundAUMByAssetType`](../tushare/macro_kr_fund_aum_by_asset_type.go) | 5000 | ✅ |
| [韩国基金资金流](https://tushare.pro/document/2?doc_id=513) | `fund_flow_kofia` | [`Macro.KRFundFlow`](../tushare/macro_kr_fund_flow.go) | 5000 | ✅ |
| [韩国货币市场基金MMF](https://tushare.pro/document/2?doc_id=514) | `fund_mmf_kofia` | [`Macro.KRMoneyMarketFundAUM`](../tushare/macro_kr_money_market_fund_aum.go) | 5000 | ✅ |
| [韩国海外投资基金规模](https://tushare.pro/document/2?doc_id=516) | `fund_overseas_kofia` | [`Macro.KROverseasFundAUM`](../tushare/macro_kr_overseas_fund_aum.go) | 5000 | ✅ |
| [韩国分销渠道划分的销售余额](https://tushare.pro/document/2?doc_id=515) | `fund_sales_kofia` | [`Macro.KRFundSalesByChannel`](../tushare/macro_kr_fund_sales_by_channel.go) | 5000 | ✅ |

## [大模型语料](https://tushare.pro/document/2?doc_id=142)

| 数据接口 | TuShare API | Go 方法 | 最低积分 | 状态 |
| --- | --- | --- | ---: | :---: |
| [金融科技发展奖获奖](https://tushare.pro/document/2?doc_id=534) | `fintech_award` | [`Corpus.FinTechAward`](../tushare/corpus_fin_tech_award.go) | 免费 | ✅ |
| [国家政策库](https://tushare.pro/document/2?doc_id=406) | `npr` | [`Corpus.NationalPolicy`](../tushare/corpus_national_policy.go) | 单独授权 | ✅ |
| [券商研究报告](https://tushare.pro/document/2?doc_id=415) | `research_report` | [`Corpus.BrokerResearchReport`](../tushare/corpus_broker_research_report.go) | 单独授权 | ✅ |
| [央行货币政策执行报告](https://tushare.pro/document/2?doc_id=465) | `monetary_policy` | [`Corpus.MonetaryPolicyReport`](../tushare/corpus_monetary_policy_report.go) | 单独授权 | ✅ |
| [新闻快讯（短讯）](https://tushare.pro/document/2?doc_id=143) | `news` | [`Corpus.NewsFlash`](../tushare/corpus_news_flash.go) | 单独授权 | ✅ |
| [新闻通讯（长篇）](https://tushare.pro/document/2?doc_id=195) | `major_news` | [`Corpus.NewsArticle`](../tushare/corpus_news_article.go) | 单独授权 | ✅ |
| [新闻联播文字稿](https://tushare.pro/document/2?doc_id=154) | `cctv_news` | [`Corpus.CCTVNewsTranscript`](../tushare/corpus_cctv_news_transcript.go) | 单独授权 | ✅ |
| [上市公司公告](https://tushare.pro/document/2?doc_id=176) | `anns_d` | [`Corpus.CompanyAnnouncement`](../tushare/corpus_company_announcement.go) | 单独授权 | ✅ |
| [上证e互动问答](https://tushare.pro/document/2?doc_id=366) | `irm_qa_sh` | [`Corpus.InvestorQASSE`](../tushare/corpus_investor_qa_sse.go) | 单独授权 | ✅ |
| [深证易互动问答](https://tushare.pro/document/2?doc_id=367) | `irm_qa_sz` | [`Corpus.InvestorQASZSE`](../tushare/corpus_investor_qa_szse.go) | 单独授权 | ✅ |
| [海外AI产业链指标列表](https://tushare.pro/document/2?doc_id=550) | `aichain_ind` | [`Corpus.AIIndustryChainIndicatorList`](../tushare/corpus_ai_industry_chain_indicator_list.go) | 单独授权 | ✅ |
| [海外AI产业链指标数据](https://tushare.pro/document/2?doc_id=551) | `aichain_data` | [`Corpus.AIIndustryChainIndicatorValue`](../tushare/corpus_ai_industry_chain_indicator_value.go) | 单独授权 | ✅ |

## [期货](https://tushare.pro/document/2?doc_id=134)

| 数据接口 | TuShare API | Go 方法 | 最低积分 | 状态 |
| --- | --- | --- | ---: | :---: |
| [期货合约信息](https://tushare.pro/document/2?doc_id=135) | `fut_basic` | [`Futures.FuturesContractBasic`](../tushare/futures_contract_basic.go) | 2000 | ✅ |
| [期货交易日历](https://tushare.pro/document/2?doc_id=467) | `fut_trade_cal` | [`Futures.FuturesTradingCalendar`](../tushare/futures_trading_calendar.go) | 2000 | ✅ |
| [期货日线行情](https://tushare.pro/document/2?doc_id=138) | `fut_daily` | [`Futures.FuturesDailyBar`](../tushare/futures_daily_bar.go) | 2000 | ✅ |
| [期货复权行情](https://tushare.pro/document/2?doc_id=492) | `fut_daily_adj` | [`Futures.FuturesAdjustedDailyBar`](../tushare/futures_adjusted_daily_bar.go) | 5000 | ✅ |
| [期货复权因子](https://tushare.pro/document/2?doc_id=499) | `fut_adjfactor` | [`Futures.FuturesAdjustmentFactor`](../tushare/futures_adjustment_factor.go) | 5000 | ✅ |
| [期货仓单日报](https://tushare.pro/document/2?doc_id=140) | `fut_wsr` | [`Futures.FuturesDailyWarehouseReceipt`](../tushare/futures_daily_warehouse_receipt.go) | 2000 | ✅ |
| [期货每日结算参数](https://tushare.pro/document/2?doc_id=141) | `fut_settle` | [`Futures.FuturesDailySettlementParams`](../tushare/futures_daily_settlement_params.go) | 2000 | ✅ |
| [期货每日持仓排名](https://tushare.pro/document/2?doc_id=139) | `fut_holding` | [`Futures.FuturesDailyPositionRanking`](../tushare/futures_daily_position_ranking.go) | 2000 | ✅ |
| [南华期货指数日线行情](https://tushare.pro/document/2?doc_id=468) | `fut_index_daily` | [`Futures.FuturesIndexDailyBarNH`](../tushare/futures_index_daily_bar_nh.go) | 2000 | ✅ |
| [期货交易所库存周报](https://tushare.pro/document/2?doc_id=495) | `fut_inv_weekly` | [`Futures.FuturesWeeklyInventory`](../tushare/futures_weekly_inventory.go) | 5000 | ✅ |
| [期货标准仓单到期数量](https://tushare.pro/document/2?doc_id=496) | `fut_rcpt_mat` | [`Futures.FuturesWarehouseReceiptMaturity`](../tushare/futures_warehouse_receipt_maturity.go) | 5000 | ✅ |
| [郑商所期货交易参数](https://tushare.pro/document/2?doc_id=497) | `fut_trade_param` | [`Futures.FuturesTradingParamsCZCE`](../tushare/futures_trading_params_czce.go) | 5000 | ✅ |
| [中金期货交易参数](https://tushare.pro/document/2?doc_id=500) | `fut_trade_param_cfx` | [`Futures.FuturesTradingParamsCFFEX`](../tushare/futures_trading_params_cffex.go) | 5000 | ✅ |
| [广州期货交易参数](https://tushare.pro/document/2?doc_id=501) | `fut_trade_param_gfe` | [`Futures.FuturesTradingParamsGFEX`](../tushare/futures_trading_params_gfex.go) | 5000 | ✅ |
| [大连商品交易所交易参数](https://tushare.pro/document/2?doc_id=502) | `fut_trade_param_dce` | [`Futures.FuturesTradingParamsDCE`](../tushare/futures_trading_params_dce.go) | 5000 | ✅ |
| [期货主力与连续合约](https://tushare.pro/document/2?doc_id=189) | `fut_mapping` | [`Futures.FuturesContractMapping`](../tushare/futures_contract_mapping.go) | 2000 | ✅ |
| [期货主要品种交易周报](https://tushare.pro/document/2?doc_id=216) | `fut_weekly_detail` | [`Futures.FuturesWeeklyTradingReport`](../tushare/futures_weekly_trading_report.go) | 600 | ✅ |
| [期货合约涨跌停价格](https://tushare.pro/document/2?doc_id=368) | `ft_limit` | [`Futures.FuturesDailyPriceLimit`](../tushare/futures_daily_price_limit.go) | 5000 | ✅ |
| [期货实时分钟行情](https://tushare.pro/document/2?doc_id=340) | `rt_fut_min` | [`Futures.FuturesRealtimeMinuteBar`](../tushare/futures_realtime_minute_bar.go) | 单独授权 | ✅ |
| [期货历史分钟行情](https://tushare.pro/document/2?doc_id=313) | `ft_mins` | [`Futures.FuturesMinuteBar`](../tushare/futures_minute_bar.go) | 单独授权 | ✅ |

## [现货](https://tushare.pro/document/2?doc_id=283)

| 数据接口 | TuShare API | Go 方法 | 最低积分 | 状态 |
| --- | --- | --- | ---: | :---: |
| [上海黄金基础信息](https://tushare.pro/document/2?doc_id=284) | `sge_basic` | [`Spot.SpotBasicSGE`](../tushare/spot_basic_sge.go) | 5000 | ✅ |
| [上海黄金现货日行情](https://tushare.pro/document/2?doc_id=285) | `sge_daily` | [`Spot.SpotDailyBarSGE`](../tushare/spot_daily_bar_sge.go) | 2000 | ✅ |

## [期权](https://tushare.pro/document/2?doc_id=157)

| 数据接口 | TuShare API | Go 方法 | 最低积分 | 状态 |
| --- | --- | --- | ---: | :---: |
| [期权品种](https://tushare.pro/document/2?doc_id=542) | `opt_undl` | [`Options.OptionProduct`](../tushare/options_product.go) | 5000 | ✅ |
| [期权合约信息](https://tushare.pro/document/2?doc_id=158) | `opt_basic` | [`Options.OptionContractBasic`](../tushare/options_contract_basic.go) | 5000 | ✅ |
| [期权日线行情](https://tushare.pro/document/2?doc_id=159) | `opt_daily` | [`Options.OptionDailyBar`](../tushare/options_daily_bar.go) | 2000 | ✅ |
| [期权风险指标日报](https://tushare.pro/document/2?doc_id=543) | `opt_factor` | [`Options.OptionDailyRiskIndicators`](../tushare/options_daily_risk_indicators.go) | 6000 | ✅ |
| [期权交易日报](https://tushare.pro/document/2?doc_id=544) | `opt_mkt_d` | [`Options.OptionDailyTradingReport`](../tushare/options_daily_trading_report.go) | 6000 | ✅ |
| [期权交易月报](https://tushare.pro/document/2?doc_id=545) | `opt_mkt_m` | [`Options.OptionMonthlyTradingReport`](../tushare/options_monthly_trading_report.go) | 6000 | ✅ |
| [期权经营机构交易](https://tushare.pro/document/2?doc_id=546) | `opt_vol_org` | [`Options.OptionDailyBrokerVolumeRanking`](../tushare/options_daily_broker_volume_ranking.go) | 6000 | ✅ |
| [期权经营机构持仓](https://tushare.pro/document/2?doc_id=547) | `opt_oi_org` | [`Options.OptionDailyBrokerOpenInterestRanking`](../tushare/options_daily_broker_open_interest_ranking.go) | 6000 | ✅ |
| [期权持仓排名](https://tushare.pro/document/2?doc_id=548) | `opt_rank_org` | [`Options.OptionDailyMemberRanking`](../tushare/options_daily_member_ranking.go) | 6000 | ✅ |
| [期权分钟行情](https://tushare.pro/document/2?doc_id=341) | `opt_mins` | [`Options.OptionMinuteBar`](../tushare/options_minute_bar.go) | 单独授权 | ✅ |

## [量化因子](https://tushare.pro/document/2?doc_id=485)

| 数据接口 | TuShare API | Go 方法 | 最低积分 | 状态 |
| --- | --- | --- | ---: | :---: |
| [因子列表](https://tushare.pro/document/2?doc_id=486) | `factor_list` | [`Stock.FactorList`](../tushare/stock_factor_list.go) | 单独授权 | ✅ |
| [因子数据](https://tushare.pro/document/2?doc_id=490) | `factor_value` | [`Stock.FactorValue`](../tushare/stock_factor_value.go) | 单独授权（5000 积分可试用） | ✅ |

## 未列入的接口

截至 2026-12-29，[TuShare 官方目录](https://tushare.pro/document/2)中还有 **15 个文档条目**没有对应的 Go 方法。下表按文档页统计，同一方法的不同用法可能各占一页。点击名称可查看官方说明。

[积分未明确（8）](#积分未明确) · [不支持 HTTP（3）](#不支持-http) · [停止更新（4）](#停止更新)

### 积分未明确

以下文档没有给出具体积分门槛。请向 TuShare 确认账号权限。

| 分类 | 数据接口 | TuShare API | 积分要求 |
| --- | --- | --- | --- |
| 股票 | [股票曾用名](https://tushare.pro/document/2?doc_id=100) | `namechange` | 未注明 |
| 股票 | [沪深股通十大成交股](https://tushare.pro/document/2?doc_id=48) | `hsgt_top10` | 未注明 |
| 期货 | [期货周/月线行情(每日更新)](https://tushare.pro/document/2?doc_id=337) | `fut_weekly_monthly` | 未注明 |
| 宏观经济 | [美国核心 PCE 物价指数](https://tushare.pro/document/2?doc_id=530) | `us_pce` | 未注明 |
| 自选组合 | [组合列表](https://tushare.pro/document/2?doc_id=446) | `p_list` | 未注明 |
| 自选组合 | [成分查询](https://tushare.pro/document/2?doc_id=449) | `p_get` | 未注明 |
| 自选组合 | [组合保存](https://tushare.pro/document/2?doc_id=445) | `p_save` | 未注明 |
| 自选组合 | [组合删除](https://tushare.pro/document/2?doc_id=447) | `p_delete` | 未注明 |

### 不支持 HTTP

以下数据需要通过其他方式获取。

| 分类 | 数据接口 | TuShare API | 获取方式 |
| --- | --- | --- | --- |
| 股票 | [复权行情](https://tushare.pro/document/2?doc_id=146) | `pro_bar` | Python SDK 动态计算 |
| 股票 | [通用行情接口](https://tushare.pro/document/2?doc_id=109) | `pro_bar` | Python SDK |
| 期货 | [期货历史 Tick 行情](https://tushare.pro/document/2?doc_id=314) | — | 仅提供 CSV 文件 |

### 停止更新

官方目录已标记停更，保留文档链接供查阅历史说明。

| 分类 | 数据接口 | TuShare API | 状态 |
| --- | --- | --- | --- |
| 股票 | [股票开户数据](https://tushare.pro/document/2?doc_id=164) | `stk_account` | 停更 |
| 股票 | [转融券交易汇总](https://tushare.pro/document/2?doc_id=332) | `slb_sec` | 停更 |
| 股票 | [转融券交易明细](https://tushare.pro/document/2?doc_id=333) | `slb_sec_detail` | 停更 |
| 股票 | [做市借券交易汇总](https://tushare.pro/document/2?doc_id=334) | `slb_len_mm` | 停更 |
